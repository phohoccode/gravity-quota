package agy

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInspectUsageRejectsUnrelatedResponses(t *testing.T) {
	for name, input := range map[string]string{
		"malformed":          `{`,
		"generic success":    `{"status":"SUCCESS","response":"text"}`,
		"missing groups":     `{"command":{"name":"usage","data":{}}}`,
		"unsuccessful usage": `{"status":"ERROR","command":{"name":"usage","data":{"groups":[]}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := inspectUsage([]byte(input)); err == nil {
				t.Fatal("expected invalid usage response to be rejected")
			}
		})
	}
}

func TestInspectUsageReportsKnownTypesWithoutValues(t *testing.T) {
	// A parser-only input. Live results are verified separately against agy.
	input := `{"command":{"name":"usage","data":{"groups":[{"buckets":[
		{"id":"private-value","remaining_fraction":0,"reset_time":null,"private-field":"hidden"}
	]}]}}}`
	report, err := inspectUsage([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if report.GroupCount != 1 || report.BucketCount != 1 {
		t.Fatalf("unexpected counts: %+v", report)
	}
	for field, expected := range map[string]string{"id": "string", "remaining_fraction": "number", "reset_time": "null"} {
		types := report.BucketFields[field]
		if len(types) != 1 || types[0] != expected {
			t.Errorf("%s has types %v, want %s", field, types, expected)
		}
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "private-") {
		t.Fatal("the schema report exposed an unrecognized field or a raw value")
	}
}
