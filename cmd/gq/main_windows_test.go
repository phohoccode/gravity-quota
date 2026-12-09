package main

import (
	"bytes"
	"gravityquota/internal/buildinfo"
	"path/filepath"
	"strings"
	"testing"
)

func runCLI(args ...string) (string, error) {
	command := rootCommand()
	var stdout, stderr bytes.Buffer
	command.SetOut(&stdout)
	command.SetErr(&stderr)
	command.SetArgs(args)
	err := command.Execute()
	return stdout.String() + stderr.String(), err
}

func TestVersionAndCommandValidation(t *testing.T) {
	output, err := runCLI("version")
	if err != nil || output != "gq "+buildinfo.Current().Version+"\n" {
		t.Fatalf("version output = %q, error = %v", output, err)
	}
	if _, err := runCLI("watch", "--interval=1s"); err == nil || !strings.Contains(err.Error(), "at least 5s") {
		t.Fatalf("short watch interval error = %v", err)
	}
	if _, err := runCLI("--timeout=0", "add", "sample"); err == nil || !strings.Contains(err.Error(), "timeout must be positive") {
		t.Fatalf("invalid timeout error = %v", err)
	}
}

func TestProfileCLIAddListAndConfirmedRemove(t *testing.T) {
	root := filepath.Join(t.TempDir(), "managed")
	args := []string{"--data-dir", root}
	if _, err := runCLI(append(args, "add", "sample")...); err != nil {
		t.Fatal(err)
	}
	output, err := runCLI(append(args, "list")...)
	if err != nil || output != "sample\n" {
		t.Fatalf("listed profiles = %q, error = %v", output, err)
	}
	if _, err := runCLI(append(args, "remove", "sample")...); err == nil || !strings.Contains(err.Error(), "add --yes") {
		t.Fatalf("unconfirmed removal error = %v", err)
	}
	output, err = runCLI(append(args, "list")...)
	if err != nil || output != "sample\n" {
		t.Fatalf("unconfirmed removal changed profiles: %q, error = %v", output, err)
	}
	if _, err := runCLI(append(args, "remove", "sample", "--yes")...); err != nil {
		t.Fatal(err)
	}
	output, err = runCLI(append(args, "list")...)
	if err != nil || output != "" {
		t.Fatalf("removed profile remains in CLI list: %q, error = %v", output, err)
	}
}
