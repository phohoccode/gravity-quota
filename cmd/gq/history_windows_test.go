package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestHistoryCLILocalJSONAndValidation(t *testing.T) {
	root := filepath.Join(t.TempDir(), "managed")
	run := func(args ...string) (string, error) {
		cmd := rootCommand()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs(append([]string{"--data-dir", root, "--agy", filepath.Join(t.TempDir(), "missing-agy.exe")}, args...))
		err := cmd.Execute()
		return out.String(), err
	}
	for _, args := range [][]string{{"history", "--json"}, {"history", "series", "--json"}, {"history", "stats", "--json"}, {"history", "settings", "--json"}, {"analytics", "--profile-id", "synthetic", "--json"}} {
		out, err := run(args...)
		if err != nil || !json.Valid([]byte(out)) {
			t.Fatalf("local command %v: %q %v", args, out, err)
		}
	}
	for _, args := range [][]string{{"history", "clear", "--all"}, {"history", "clear", "--yes"}, {"history", "--from", "2026-12-01T00:00:00Z"}, {"history", "--limit", "500001"}, {"history", "--range", "999d"}, {"history", "settings", "--retention", "8"}, {"analytics", "--compare", "a,b,c"}, {"history", "clear", "extra", "args", "--yes"}} {
		if _, err := run(args...); err == nil {
			t.Fatalf("invalid command accepted: %v", args)
		}
	}
	if out, err := run("history", "export", "--out", "samples.json", "--format", "json", "--json"); err != nil || !json.Valid([]byte(out)) {
		t.Fatalf("export: %q %v", out, err)
	}
	data, err := os.ReadFile(filepath.Join(root, "exports", "samples.json"))
	if err != nil || !json.Valid(data) {
		t.Fatal("invalid export", err)
	}
	if _, err := run("history", "export", "--out", "samples.json", "--format", "json"); err == nil {
		t.Fatal("CLI implicit overwrite")
	}
	if _, err := run("history", "export", "--out", "../escape.json", "--format", "json"); err == nil {
		t.Fatal("CLI export escaped root")
	}
	if out, err := run("history", "clear", "--all", "--yes", "--json"); err != nil || !json.Valid([]byte(out)) {
		t.Fatalf("confirmed clear %q %v", out, err)
	}
}
