package agy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

var versionPattern = regexp.MustCompile(`(?m)^v?([0-9]+\.[0-9]+\.[0-9]+)(?:[+\-][0-9A-Za-z.\-]+)?\s*$`)

type Report struct {
	Source       string              `json:"source"`
	Version      string              `json:"agy_version"`
	ElapsedMS    int64               `json:"usage_elapsed_ms"`
	GroupCount   int                 `json:"group_count"`
	BucketCount  int                 `json:"bucket_count"`
	BucketFields map[string][]string `json:"bucket_field_types"`
}

// Probe executes the official CLI without inspecting its credential stores.
func Probe(ctx context.Context, binary string) (Report, error) {
	client, err := Open(binary)
	if err != nil {
		return Report{}, err
	}
	version, err := client.Version(ctx)
	if err != nil {
		return Report{}, err
	}

	started := time.Now()
	out, err := run(ctx, client.path, "usage", "--json")
	if err != nil {
		return Report{}, fmt.Errorf("agy %s: %w", version, err)
	}
	elapsed := time.Since(started)
	report, err := inspectUsage(out)
	if err != nil {
		return Report{}, fmt.Errorf("agy %s: %w", version, err)
	}
	report.Source = "agy usage --json"
	report.Version = version
	report.ElapsedMS = elapsed.Milliseconds()
	return report, nil
}

func run(ctx context.Context, path string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = append(cmd.Environ(), "AGY_CLI_DISABLE_AUTO_UPDATE=true")
	cmd.WaitDelay = 2 * time.Second
	var out, stderr cappedBuffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	err := runCommand(cmd)
	if err == nil {
		if out.truncated {
			return nil, ErrSchema
		}
		return out.Bytes(), nil
	}
	if ctx.Err() != nil {
		return nil, fmt.Errorf("agy %s: %w", strings.Join(args, " "), ctx.Err())
	}
	if exit, ok := err.(*exec.ExitError); ok {
		if requiresLogin(stderr.String()) || requiresLogin(out.String()) {
			return nil, fmt.Errorf("agy %s exited %d and requested authentication. Sign in using the official agy CLI", strings.Join(args, " "), exit.ExitCode())
		}
	}
	return nil, fmt.Errorf("agy %s failed: %w", strings.Join(args, " "), err)
}

func inspectUsage(out []byte) (Report, error) {
	var envelope struct {
		Status  string `json:"status"`
		Command struct {
			Name string `json:"name"`
			Data struct {
				Groups *[]struct {
					Buckets []map[string]json.RawMessage `json:"buckets"`
				} `json:"groups"`
			} `json:"data"`
		} `json:"command"`
	}
	if err := json.Unmarshal(bytes.TrimPrefix(out, []byte{0xef, 0xbb, 0xbf}), &envelope); err != nil {
		return Report{}, fmt.Errorf("agy returned invalid or incompatible JSON")
	}
	if envelope.Status != "" && envelope.Status != "SUCCESS" {
		return Report{}, fmt.Errorf("agy reported an unsuccessful command")
	}
	if envelope.Command.Name != "usage" || envelope.Command.Data.Groups == nil {
		return Report{}, fmt.Errorf("agy response has no recognizable usage groups")
	}
	groups := *envelope.Command.Data.Groups
	report := Report{GroupCount: len(groups), BucketFields: make(map[string][]string)}
	// Record only known field names and JSON types. Values may contain account data.
	for _, group := range groups {
		report.BucketCount += len(group.Buckets)
		for _, bucket := range group.Buckets {
			for _, field := range []string{"id", "name", "description", "window", "limit", "remaining", "remaining_fraction", "remaining_count", "reset_time", "disabled", "exhausted"} {
				if value, ok := bucket[field]; ok {
					report.BucketFields[field] = addType(report.BucketFields[field], value)
				}
			}
		}
	}
	return report, nil
}

func addType(types []string, value json.RawMessage) []string {
	kind := "number"
	switch value[0] {
	case '"':
		kind = "string"
	case 't', 'f':
		kind = "boolean"
	case 'n':
		kind = "null"
	case '{':
		kind = "object"
	case '[':
		kind = "array"
	}
	for _, seen := range types {
		if seen == kind {
			return types
		}
	}
	return append(types, kind)
}
