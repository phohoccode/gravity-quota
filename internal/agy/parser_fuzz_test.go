package agy

import (
	"errors"
	"testing"
	"unicode"
)

func FuzzParseQuota(f *testing.F) {
	f.Add(`{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"Weekly","buckets":[{"name":"Five Hour","remaining_fraction":0.5,"remaining_count":20,"reset_time":"2026-12-09T10:00:00Z"}]}]}}`)
	f.Add(`{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[]}}}`)
	f.Add(`{"status":"ERROR"}`)
	f.Add(`{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"buckets":[{"remaining_fraction":1.1}]}]}}}`)
	f.Fuzz(func(t *testing.T, input string) {
		snapshot, err := parseQuota([]byte(input))
		if err != nil {
			if !errors.Is(err, ErrSchema) {
				t.Fatalf("parser returned unexpected error: %v", err)
			}
			return
		}
		for _, group := range snapshot.Groups {
			if hasTerminalControl(group.Name) {
				t.Fatalf("group name retained terminal controls: %q", group.Name)
			}
			for _, bucket := range group.Buckets {
				if hasTerminalControl(bucket.Name) || hasTerminalControl(bucket.Window) {
					t.Fatalf("bucket label retained terminal controls: %+v", bucket)
				}
				if bucket.Fraction != nil && (*bucket.Fraction < 0 || *bucket.Fraction > 1) {
					t.Fatalf("parser accepted out-of-range fraction %v", *bucket.Fraction)
				}
				if bucket.Count != nil && *bucket.Count < 0 {
					t.Fatalf("parser accepted negative count %d", *bucket.Count)
				}
			}
		}
	})
}

func FuzzCleanLabel(f *testing.F) {
	f.Add("model")
	f.Add("model\x1b]0;spoof\x07")
	f.Add("\u202e\u2066Unicode")
	f.Fuzz(func(t *testing.T, input string) {
		if hasTerminalControl(cleanLabel(input)) {
			t.Fatal("label sanitizer retained a control or format rune")
		}
	})
}

func hasTerminalControl(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return true
		}
	}
	return false
}
