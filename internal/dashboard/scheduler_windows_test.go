package dashboard

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"gravityquota/internal/agy"
	"gravityquota/internal/profiles"
)

type blockingSchedulerClient struct {
	soakClient
	block        bool
	entered      chan struct{}
	active, peak atomic.Int32
}

func (c *blockingSchedulerClient) Usage(ctx context.Context, home string) (agy.Snapshot, string, error) {
	if !c.block {
		return c.soakClient.Usage(ctx, home)
	}
	active := c.active.Add(1)
	defer c.active.Add(-1)
	for {
		peak := c.peak.Load()
		if active <= peak || c.peak.CompareAndSwap(peak, active) {
			break
		}
	}
	c.entered <- struct{}{}
	<-ctx.Done()
	return agy.Snapshot{}, "", ctx.Err()
}

func TestSchedulerWorkersDeduplicateAndCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store, err := profiles.Open(filepath.Join(t.TempDir(), "private"))
	if err != nil {
		t.Fatal(err)
	}
	client := &blockingSchedulerClient{entered: make(chan struct{}, 6)}
	svc := profiles.Service{Store: store, Client: client, TTL: 15 * time.Second, Timeout: time.Minute, Workers: 2}
	names := []string{}
	for i := range 6 {
		name := fmt.Sprintf("mock-%d", i)
		names = append(names, name)
		if err := svc.Add(ctx, name); err != nil {
			t.Fatal(err)
		}
		if err := svc.Login(ctx, name); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := svc.CachedResults(ctx, names)
	if err != nil {
		t.Fatal(err)
	}
	client.block = true
	m := newManager(ManagementOptions{})
	m.svc = svc
	m.ctx = ctx
	m.jobs = &sync.RWMutex{}
	m.rows = rows
	m.providerVersion = "mock"
	m.selectName(names[0])
	m.now = m.now.Add(time.Minute)
	m.syncSchedule()
	for _, p := range m.schedule.Profiles {
		p.Initial = false
	}
	cmd := m.dispatch()
	if cmd == nil {
		t.Fatal("no worker commands")
	}
	batch, ok := cmd().(tea.BatchMsg)
	if !ok || len(batch) != 2 {
		t.Fatal("expected two workers")
	}
	done := make(chan tea.Msg, 2)
	for _, work := range batch {
		go func() { done <- work() }()
	}
	for range 2 {
		select {
		case <-client.entered:
		case <-time.After(5 * time.Second):
			t.Fatal("worker blocked event loop or serialized concurrency")
		}
	}
	for range 20 {
		m, _ = m.manualRefresh(true)
		_ = m.dispatch()
	}
	if client.peak.Load() != 2 || m.schedule.Active != 2 {
		t.Fatal("duplicate requests exceeded concurrency")
	}
	cancel()
	for range 2 {
		select {
		case msg := <-done:
			m, _ = m.update(msg)
		case <-time.After(5 * time.Second):
			t.Fatal("shutdown leaked worker")
		}
	}
	if client.active.Load() != 0 || m.schedule.Active != 0 {
		t.Fatal("shutdown retained active workers")
	}
}
