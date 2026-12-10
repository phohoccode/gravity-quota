package analytics

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestDisabledPastResetAndClockRollback(t *testing.T) {
	for _, kind := range []string{"disabled", "past_reset", "clock_rollback"} {
		t.Run(kind, func(t *testing.T) {
			p, f, o := data(.8, .7, .6)
			switch kind {
			case "disabled":
				p[2].Disabled = true
			case "past_reset":
				v := p[0].At.Add(-time.Hour)
				for i := range p {
					p[i].Reset = &v
				}
			case "clock_rollback":
				o.Now = p[2].At.Add(-time.Minute)
			}
			r, err := Analyze(context.Background(), p, f, o)
			if err != nil || r.Forecast.At != nil || r.Summary.NextReset != nil {
				t.Fatalf("unsafe estimate: %+v %v", r, err)
			}
			if kind == "clock_rollback" && (r.Summary.AgeSeconds != nil || r.Summary.Current != nil) {
				t.Fatal("negative age reported as fresh")
			}
			if kind == "disabled" && r.Summary.Current != nil {
				t.Fatal("disabled quota shown as usable")
			}
		})
	}
}

func TestReportJSONSchemaAndEventTruncation(t *testing.T) {
	p, f, o := data(.9, .8, .7)
	r, err := Analyze(context.Background(), p, f, o)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"from_utc"`, `"until_utc"`, `"first_fraction"`, `"events":[]`} {
		if !bytes.Contains(b, []byte(key)) {
			t.Fatalf("missing schema field %s: %s", key, b)
		}
	}
	for _, key := range []string{`"From"`, `"Until"`, `"First"`} {
		if bytes.Contains(b, []byte(key)) {
			t.Fatal("default Go field name leaked")
		}
	}
	r.Quality.EventsTruncated = true
	var out bytes.Buffer
	if err := ExportReport(&out, r, "events", "csv"); err == nil || out.Len() != 0 {
		t.Fatal("truncated CSV silently exported")
	}
	if err := ExportReport(&out, r, "events", "json"); err != nil || !strings.Contains(out.String(), `"events_truncated":true`) {
		t.Fatal("JSON truncation metadata missing", err)
	}
}
