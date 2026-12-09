package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"gravityquota/internal/buildinfo"
)

func TestVersionMetadataJSONAndCompatibility(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"--version"}, {"version", "--json"}, {"version", "--verbose"}} {
		cmd := rootCommand()
		var out, stderr bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&stderr)
		cmd.SetArgs(args)
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		if stderr.Len() != 0 {
			t.Fatal("unexpected version stderr")
		}
		switch args[len(args)-1] {
		case "--json":
			var info buildinfo.Info
			if err := json.Unmarshal(out.Bytes(), &info); err != nil || info != buildinfo.Current() {
				t.Fatalf("JSON mismatch: %s %v", out.String(), err)
			}
		case "--verbose":
			if !strings.Contains(out.String(), buildinfo.Current().Copyright) || !strings.Contains(out.String(), "Developed by phohoccode") {
				t.Fatal("missing product info")
			}
		case "--version":
			if out.String() != "gq version "+buildinfo.Current().Version+"\n" {
				t.Fatal("flag compatibility")
			}
		default:
			if out.String() != "gq "+buildinfo.Current().Version+"\n" {
				t.Fatal("command compatibility")
			}
		}
	}
}
