package history

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestAbruptExitRollsBackUncommittedHistory(t *testing.T) {
	if os.Getenv("GQ_HISTORY_CRASH_HELPER") == "1" {
		s, err := Open(context.Background(), os.Getenv("GQ_HISTORY_CRASH_DB"), Options{AllowSynthetic: true})
		if err != nil {
			os.Exit(24)
		}
		tx, err := s.db.BeginTx(context.Background(), nil)
		if err != nil {
			os.Exit(25)
		}
		if _, err := tx.Exec("INSERT INTO profiles VALUES('partial','synthetic incomplete',1,0)"); err != nil {
			os.Exit(26)
		}
		// Simulate abrupt process loss with an uncommitted transaction/WAL.
		os.Exit(23)
	}
	s := testStore(t)
	if _, err := s.InsertBatch(context.Background(), []Observation{fixture(time.Now().UTC(), "committed")}); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestAbruptExitRollsBackUncommittedHistory$")
	cmd.Env = append(os.Environ(), "GQ_HISTORY_CRASH_HELPER=1", "GQ_HISTORY_CRASH_DB="+s.path)
	err := cmd.Run()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 23 {
		t.Fatalf("helper failed before simulated crash: %v", err)
	}
	recovered, err := Open(context.Background(), s.path, Options{AllowSynthetic: true})
	if err != nil {
		t.Fatal(err)
	}
	defer recovered.Close()
	stats, err := recovered.Stats(context.Background())
	if err != nil || stats.Observations != 1 || len(stats.Profiles) != 1 {
		t.Fatalf("partial transaction after crash: %+v %v", stats, err)
	}
	if err := recovered.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
}
