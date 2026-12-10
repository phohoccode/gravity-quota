// Package buildinfo is the single source of product identity and build metadata.
package buildinfo

import (
	"fmt"
	"runtime"
)

const (
	ProductName        = "GravityQuota"
	ExecutableName     = "gq.exe"
	CommandName        = "gq"
	Developer          = "phohoccode"
	Publisher          = Developer
	CopyrightStartYear = 2026
	Description        = "Independent Antigravity quota monitoring tool."
	FileDescription    = ProductName + " - Antigravity Quota Monitor"
	License            = "Pending owner approval"
	RepositoryURL      = "https://github.com/phohoccode/gravity-quota"
	Independence       = ProductName + " is an independent application. Not affiliated with or endorsed by Google."
)

// These string variables can be set using -X gravityquota/internal/buildinfo.Name=value.
// The copyright year is deliberately fixed, never derived from the runtime clock.
var (
	Version      = "0.4.0"
	BuildDate    = "unknown"
	GitCommit    = "unknown"
	BuildChannel = "development"
)

type Info struct {
	SchemaVersion      int    `json:"schema_version"`
	ProductName        string `json:"product_name"`
	ExecutableName     string `json:"executable_name"`
	Version            string `json:"version"`
	Developer          string `json:"developer"`
	Publisher          string `json:"publisher"`
	Copyright          string `json:"copyright"`
	CopyrightStartYear int    `json:"copyright_start_year"`
	Description        string `json:"description"`
	License            string `json:"license"`
	RepositoryURL      string `json:"repository_url"`
	BuildDate          string `json:"build_date"`
	GitCommit          string `json:"git_commit"`
	BuildChannel       string `json:"build_channel"`
	TargetOS           string `json:"target_os"`
	TargetArchitecture string `json:"target_architecture"`
}

func CopyrightNotice(ascii bool) string {
	symbol := "©"
	if ascii {
		symbol = "(c)"
	}
	return fmt.Sprintf("%s %d %s", symbol, CopyrightStartYear, Developer)
}

func Current() Info {
	fallback := func(s, def string) string {
		if s == "" {
			return def
		}
		return s
	}
	return Info{1, ProductName, ExecutableName, fallback(Version, "dev"), Developer, Publisher,
		"Copyright " + CopyrightNotice(false) + ".", CopyrightStartYear, Description, License, RepositoryURL,
		fallback(BuildDate, "unknown"), fallback(GitCommit, "unknown"), fallback(BuildChannel, "development"), runtime.GOOS, runtime.GOARCH}
}
