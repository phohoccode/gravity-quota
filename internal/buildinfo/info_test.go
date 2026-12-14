package buildinfo

import (
	"strings"
	"testing"
)

func TestIdentityAndFallback(t *testing.T) {
	info := Current()
	if info.ProductName != "GravityQuota" || info.Developer != "phohoccode" || info.Publisher != info.Developer || info.Copyright != "Copyright © 2026 phohoccode." || info.License != "MIT" || info.SchemaVersion != 1 {
		t.Fatalf("identity drift: %+v", info)
	}
	if strings.Contains(CopyrightNotice(true), "©") || CopyrightNotice(true) != "(c) 2026 phohoccode" {
		t.Fatal("ASCII branding")
	}
	originalVersion, originalDate, originalCommit, originalChannel := Version, BuildDate, GitCommit, BuildChannel
	defer func() {
		Version, BuildDate, GitCommit, BuildChannel = originalVersion, originalDate, originalCommit, originalChannel
	}()
	Version, BuildDate, GitCommit, BuildChannel = "", "", "", ""
	info = Current()
	if info.Version != "dev" || info.BuildDate != "unknown" || info.GitCommit != "unknown" || info.BuildChannel != "development" {
		t.Fatalf("fallback: %+v", info)
	}
	Version, BuildDate, GitCommit, BuildChannel = "0.2.0-rc.1", "2026-12-10T00:00:00Z", "abc123", "preview"
	info = Current()
	if info.Version != Version || info.BuildDate != BuildDate || info.GitCommit != GitCommit || info.BuildChannel != BuildChannel {
		t.Fatal("injected metadata not used")
	}
}
