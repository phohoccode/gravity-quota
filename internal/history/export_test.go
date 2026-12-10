package history

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestExportMissingValuesAndFormulaProtection(t *testing.T) {
	s := testStore(t)
	now := time.Now().UTC()
	o := fixture(now, "export")
	o.ProfileName = "=SUM(A1:A2)"
	o.Samples[0].Bucket = "+formula"
	o.Samples[0].Fraction = nil
	if _, err := s.InsertBatch(context.Background(), []Observation{o}); err != nil {
		t.Fatal(err)
	}
	f := Filter{From: now.Add(-time.Minute), Until: now.Add(time.Minute)}
	var out bytes.Buffer
	if err := Export(context.Background(), s, f, "csv", &out); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&out).ReadAll()
	if err != nil || len(rows) != 2 || rows[1][3] != "'=SUM(A1:A2)" || rows[1][8] != "'+formula" || rows[1][10] != "" || rows[1][11] != "" {
		t.Fatalf("CSV %v %v", rows, err)
	}
	out.Reset()
	if err := Export(context.Background(), s, f, "json", &out); err != nil || !json.Valid(out.Bytes()) || !strings.Contains(out.String(), `"remaining_fraction":null`) {
		t.Fatalf("null JSON %s %v", out.String(), err)
	}
}

func FuzzCSVFormulaProtection(f *testing.F) {
	for _, s := range []string{"=1+1", " \t@formula", "safe", "-12", "+SUM(A1)", "", "\r\n=1"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		v := CSVText(s)
		trimmed := strings.TrimLeft(v, " \t\r\n")
		if trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0])) {
			t.Fatal("formula prefix unprotected")
		}
	})
}
