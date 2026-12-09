package agy

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
)

type handleAuditStage struct {
	Name       string `json:"name"`
	PID        int    `json:"pid"`
	Handles    uint32 `json:"handles"`
	Goroutines int    `json:"goroutines"`
}

// TestAuditHandleGrowthStages pauses a dedicated test process so an external
// PowerShell process can inspect native handle types without changing this
// process's handle count.
func TestAuditHandleGrowthStages(t *testing.T) {
	dir := os.Getenv("GQ_AUDIT_HANDLE_STAGE_DIR")
	if dir == "" {
		t.Skip("set GQ_AUDIT_HANDLE_STAGE_DIR to run the staged Windows handle audit")
	}
	client, home := mockRuntime(t)
	t.Setenv("GQ_MOCK_AGY_SCENARIO", "hung")
	request := func() {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		_, _, err := client.Usage(ctx, home)
		cancel()
		if err == nil {
			t.Fatal("hung request unexpectedly succeeded")
		}
	}
	for range 40 {
		request()
	}
	runtime.GC()
	_ = waitForStableHandles(t, 15*time.Second)
	writeHandleAuditStage(t, dir, "warm")
	for batch := range 3 {
		for range 24 {
			request()
		}
		runtime.GC()
		writeHandleAuditStage(t, dir, "batch-"+strconv.Itoa(batch+1))
	}
}

func writeHandleAuditStage(t *testing.T, dir, name string) {
	t.Helper()
	stage := handleAuditStage{Name: name, PID: os.Getpid(), Handles: handleCount(t), Goroutines: runtime.NumGoroutine()}
	data, err := json.Marshal(stage)
	if err != nil {
		t.Fatal("encode handle audit stage")
	}
	if err := os.WriteFile(filepath.Join(dir, "stage-"+name+".json"), data, 0600); err != nil {
		t.Fatal("write handle audit stage")
	}
	ack := filepath.Join(dir, "continue-"+name)
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(ack); err == nil {
			_ = os.Remove(ack)
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("external inspector did not acknowledge stage %s", name)
}
