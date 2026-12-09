package dashboard

import (
	"fmt"
	"io"
	"strings"
	"time"

	"gravityquota/internal/agy"
	"gravityquota/internal/profiles"
)

func Print(w io.Writer, results []profiles.Result) error {
	_, err := fmt.Fprintln(w, format(results, time.Now()))
	return err
}

func format(results []profiles.Result, now time.Time) string {
	if len(results) == 0 {
		return "No profiles loaded. Use gq add <name> and gq login <name>."
	}
	var lines []string
	for _, result := range results {
		lines = append(lines, result.Name+"  ["+result.Status+"]")
		if result.Error != "" {
			lines = append(lines, "  "+result.Error)
		}
		if result.RetryAfter != nil {
			lines = append(lines, "  Retry after "+result.RetryAfter.Local().Format("15:04:05 MST"))
		}
		if result.Snapshot != nil {
			lines = append(lines, "  Fetched "+result.Snapshot.FetchedAt.Local().Format("2006-01-02 15:04:05 MST"))
			for _, group := range result.Snapshot.Groups {
				lines = append(lines, "  "+group.Name)
				for _, bucket := range group.Buckets {
					lines = append(lines, "    "+formatBucket(bucket, now))
				}
			}
			if len(result.Snapshot.Groups) == 0 {
				lines = append(lines, "  No quota groups reported")
			}
		}
		lines = append(lines, "")
	}
	return strings.Join(lines[:len(lines)-1], "\n")
}

func formatBucket(bucket agy.Bucket, now time.Time) string {
	label := bucket.Name
	if bucket.Window != "" && !strings.EqualFold(bucket.Window, label) {
		label += " (" + bucket.Window + ")"
	}
	reset := "reset time unavailable"
	if bucket.Reset != nil {
		wait := bucket.Reset.Sub(now)
		reset = "reset due " + bucket.Reset.Local().Format("2006-01-02 15:04 MST")
		if wait > 0 {
			reset = "resets " + bucket.Reset.Local().Format("2006-01-02 15:04 MST") +
				" (in " + max(time.Second, wait.Round(time.Second)).String() + ")"
		}
	}
	return label + " · " + remainingQuota(bucket) + " · " + reset
}

func remainingQuota(bucket agy.Bucket) string {
	switch {
	case bucket.Disabled:
		return "disabled"
	case bucket.Count != nil:
		return fmt.Sprintf("%d remaining", *bucket.Count)
	case bucket.Fraction != nil:
		return fmt.Sprintf("%.1f%% remaining", *bucket.Fraction*100)
	case bucket.Exhausted:
		return "exhausted"
	default:
		return "quota unavailable"
	}
}
