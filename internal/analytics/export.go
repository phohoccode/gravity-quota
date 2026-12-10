package analytics

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"gravityquota/internal/history"
)

func ExportReport(w io.Writer, r Report, kind, format string) error {
	if kind == "events" && format == "csv" && r.Quality.EventsTruncated {
		return errors.New("event CSV would be incomplete; choose a smaller range or JSON with events_truncated metadata")
	}
	if format == "json" {
		if kind == "events" {
			return json.NewEncoder(w).Encode(struct {
				Schema    int     `json:"schema_version"`
				ProfileID string  `json:"profile_id"`
				GroupID   string  `json:"group_id"`
				BucketID  string  `json:"bucket_id"`
				Events    []Event `json:"events"`
				Truncated bool    `json:"events_truncated"`
			}{1, r.ProfileID, r.GroupID, r.BucketID, r.Events, r.Quality.EventsTruncated})
		}
		if kind == "summary" {
			return json.NewEncoder(w).Encode(r)
		}
		return errors.New("invalid analytics export kind")
	}
	if format != "csv" {
		return errors.New("format must be csv or json")
	}
	csvWriter := csv.NewWriter(w)
	if kind == "events" {
		if err := csvWriter.Write([]string{"profile_id", "quota_group", "quota_bucket", "interval_start_utc", "observed_at_utc", "event_type", "previous_fraction", "current_fraction", "evidence"}); err != nil {
			return err
		}
		for _, e := range r.Events {
			if err := csvWriter.Write([]string{history.CSVText(r.ProfileID), history.CSVText(r.Group), history.CSVText(r.Bucket), e.From.UTC().Format(time.RFC3339Nano), e.At.UTC().Format(time.RFC3339Nano), history.CSVText(e.Type), history.Float(e.Previous), history.Float(e.Current), history.CSVText(e.Evidence)}); err != nil {
				return err
			}
		}
	} else if kind == "summary" {
		if err := csvWriter.Write([]string{"profile_id", "profile_name", "quota_group", "quota_bucket", "observation_count", "current_remaining_fraction", "observed_decrease_pp", "net_change_pp", "average_decrease_pp_per_hour", "peak_decrease_pp_per_hour", "coverage_fraction", "observation_gaps", "observed_reset_count", "forecast_confidence", "forecast_reason"}); err != nil {
			return err
		}
		if err := csvWriter.Write([]string{history.CSVText(r.ProfileID), history.CSVText(r.ProfileName), history.CSVText(r.Group), history.CSVText(r.Bucket), fmt.Sprint(r.Summary.Count), history.Float(r.Summary.Current), history.Float(r.Summary.ObservedDecreasePP), history.Float(r.Summary.NetChangePP), history.Float(r.Summary.AverageRate), history.Float(r.Summary.PeakRate), fmt.Sprint(r.Quality.Coverage), fmt.Sprint(r.Quality.Gaps), fmt.Sprint(r.Summary.ResetCount), history.CSVText(r.Forecast.Confidence), history.CSVText(r.Forecast.Reason)}); err != nil {
			return err
		}
	} else {
		return errors.New("invalid analytics export kind")
	}
	csvWriter.Flush()
	return csvWriter.Error()
}
