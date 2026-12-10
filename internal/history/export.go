package history

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

func CSVText(text string) string {
	// Spreadsheet applications may evaluate formulas even after whitespace.
	trimmed := strings.TrimLeft(text, " \t\r\n")
	if trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return "'" + text
	}
	return text
}
func utc(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}
func Float(v *float64) string {
	if v == nil {
		return ""
	}
	return strconv.FormatFloat(*v, 'g', -1, 64)
}
func Export(ctx context.Context, store *Store, filter Filter, format string, out io.Writer) error {
	if format != "csv" && format != "json" {
		return errors.New("export format must be csv or json")
	}
	if format == "csv" {
		w := csv.NewWriter(out)
		if err := w.Write([]string{"observed_at_utc", "observation_id", "profile_id", "profile_name", "identity_generation", "group_id", "bucket_id", "quota_group", "quota_bucket", "quota_window", "remaining_fraction", "remaining_percent", "reset_at_utc", "observation_source", "event_type", "remaining_count", "disabled", "exhausted", "provider_version"}); err != nil {
			return err
		}
		err := store.WalkExport(ctx, filter, func(p Point) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			percent := ""
			if p.Fraction != nil {
				percent = strconv.FormatFloat(*p.Fraction*100, 'g', -1, 64)
			}
			count := ""
			if p.Count != nil {
				count = strconv.FormatInt(*p.Count, 10)
			}
			return w.Write([]string{p.At.UTC().Format(time.RFC3339Nano), CSVText(p.ObservationID), CSVText(p.ProfileID), CSVText(p.ProfileName), CSVText(p.Generation), CSVText(p.GroupID), CSVText(p.BucketID), CSVText(p.Group), CSVText(p.Bucket), CSVText(p.Window), Float(p.Fraction), percent, utc(p.Reset), CSVText(p.Source), "", count, strconv.FormatBool(p.Disabled), strconv.FormatBool(p.Exhausted), CSVText(p.ProviderVersion)})
		})
		w.Flush()
		return errors.Join(err, w.Error())
	}
	if _, err := io.WriteString(out, `{"schema_version":1,"kind":"quota_samples","samples":[`); err != nil {
		return err
	}
	first := true
	encoder := json.NewEncoder(out)
	err := store.WalkExport(ctx, filter, func(p Point) error {
		if !first {
			if _, err := io.WriteString(out, ","); err != nil {
				return err
			}
		}
		first = false
		var percent *float64
		if p.Fraction != nil {
			v := *p.Fraction * 100
			percent = &v
		}
		return encoder.Encode(struct {
			Point
			Percent *float64 `json:"remaining_percent"`
		}{p, percent})
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "]}")
	return err
}
