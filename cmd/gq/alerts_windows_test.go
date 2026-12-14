//go:build windows

package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestAlertsCLICommands(t *testing.T) {
	root := filepath.Join(t.TempDir(), "gq-data")
	run := func(args ...string) string {
		t.Helper()
		cmd := rootCommand()
		var out, stderr bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&stderr)
		cmd.SetArgs(append([]string{"--data-dir", root}, args...))
		if err := cmd.Execute(); err != nil {
			t.Fatalf("gq %v failed: %v (stderr: %s)", args, err, stderr.String())
		}
		return out.String()
	}

	// Default status should be enabled at 20%.
	var status struct {
		SchemaVersion int    `json:"schema_version"`
		Active        bool   `json:"active"`
		Muted         bool   `json:"muted"`
		Status        string `json:"status"`
		Config        struct {
			Enabled      bool `json:"enabled"`
			LowThreshold int  `json:"low_threshold_percent"`
			NotifyReset  bool `json:"notify_reset"`
			NotifyAuth   bool `json:"notify_auth"`
		} `json:"config"`
	}
	if err := json.Unmarshal([]byte(run("alerts", "status", "--json")), &status); err != nil {
		t.Fatal(err)
	}
	if !status.Active || status.Muted || !status.Config.Enabled || status.Config.LowThreshold != 20 {
		t.Fatalf("unexpected default alerts status: %+v", status)
	}

	// Mute 2h -> active=false, muted=true.
	if out := run("alerts", "mute", "2h"); !strings.Contains(out, "muted") {
		t.Fatalf("unexpected mute output: %q", out)
	}
	if err := json.Unmarshal([]byte(run("alerts", "status", "--json")), &status); err != nil {
		t.Fatal(err)
	}
	if status.Active || !status.Muted {
		t.Fatalf("expected muted status: %+v", status)
	}

	// Unmute -> active=true.
	run("alerts", "unmute")
	if err := json.Unmarshal([]byte(run("alerts", "status", "--json")), &status); err != nil {
		t.Fatal(err)
	}
	if !status.Active || status.Muted {
		t.Fatalf("expected unmuted status: %+v", status)
	}

	// Config threshold + disable/enable.
	run("alerts", "config", "--threshold", "15", "--reset=false")
	run("alerts", "disable")
	if err := json.Unmarshal([]byte(run("alerts", "status", "--json")), &status); err != nil {
		t.Fatal(err)
	}
	if status.Config.Enabled || status.Config.LowThreshold != 15 || status.Config.NotifyReset {
		t.Fatalf("config/disable not persisted: %+v", status)
	}
	run("alerts", "enable")
	if err := json.Unmarshal([]byte(run("alerts", "status", "--json")), &status); err != nil {
		t.Fatal(err)
	}
	if !status.Config.Enabled || !status.Active {
		t.Fatalf("enable not persisted: %+v", status)
	}
}
