package agy

import (
	"fmt"
	"testing"
)

func TestParserPreservesFractionIdentityAndMissingValues(t *testing.T) {
	for _, raw := range []string{"1", "0.42", "0", "0.99996", "null"} {
		input := fmt.Sprintf(`{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"id":"g","name":"Model group","buckets":[{"id":"b","window":"5h","remaining_fraction":%s,"reset_time":"2026-12-10T10:00:00Z"}]}]}}}`, raw)
		snapshot, err := parseQuota([]byte(input))
		if err != nil {
			t.Fatal(err)
		}
		group := snapshot.Groups[0]
		bucket := group.Buckets[0]
		if group.ID != "g" || bucket.ID != "b" || bucket.Window != "5h" || bucket.Reset == nil || bucket.Reset.UTC().Hour() != 10 || snapshot.FetchedAt.IsZero() {
			t.Fatal("parser changed quota identity or timestamp")
		}
		if raw == "null" {
			if bucket.Fraction != nil {
				t.Fatal("missing fraction defaulted to a percentage")
			}
		} else if bucket.Fraction == nil || fmt.Sprint(*bucket.Fraction) != raw {
			t.Fatal("parser changed the fraction scale")
		}
	}
	for _, raw := range []string{"42", "100", "-1", "1.01"} {
		input := fmt.Sprintf(`{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"buckets":[{"remaining_fraction":%s}]}]}}}`, raw)
		if _, err := parseQuota([]byte(input)); err == nil {
			t.Fatal("percentage was silently accepted as a fraction")
		}
	}
}
