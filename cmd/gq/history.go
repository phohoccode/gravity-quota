package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"gravityquota/internal/analytics"
	"gravityquota/internal/history"
	"gravityquota/internal/profiles"
)

type historyFlags struct {
	rangeValue, from, until, profileID, groupID, bucketID string
	json                                                  bool
	limit                                                 int
}

func historyRange(value string) (time.Duration, error) {
	if strings.HasSuffix(value, "d") {
		days, err := strconv.Atoi(strings.TrimSuffix(value, "d"))
		if err != nil || days < 1 || days > 365 {
			return 0, errors.New("range days must be between 1 and 365")
		}
		return time.Duration(days) * 24 * time.Hour, nil
	}
	d, err := time.ParseDuration(value)
	if err != nil || d < time.Minute || d > 365*24*time.Hour {
		return 0, errors.New("range must be 1m–8760h or 1d–365d")
	}
	return d, nil
}
func (c *settings) localHistory(cmd *cobra.Command) (profiles.Service, profiles.DashboardSettings, error) {
	if c.timeout <= 0 {
		return profiles.Service{}, profiles.DashboardSettings{}, errors.New("timeout must be positive")
	}
	store, err := profiles.Open(c.root)
	if err != nil {
		return profiles.Service{}, profiles.DashboardSettings{}, err
	}
	preferences, err := store.LoadDashboardSettings(cmd.Context())
	if err != nil {
		return profiles.Service{}, preferences, err
	}
	return profiles.Service{Store: store, History: store.HistoryManager(preferences.History, "")}, preferences, nil
}
func historyFilter(ctx context.Context, store profiles.Store, args []string, flags historyFlags) (history.Filter, error) {
	now := time.Now().UTC()
	duration, err := historyRange(flags.rangeValue)
	if err != nil {
		return history.Filter{}, err
	}
	filter := history.Filter{ProfileID: flags.profileID, GroupID: flags.groupID, BucketID: flags.bucketID, From: now.Add(-duration), Until: now, Limit: flags.limit}
	if len(args) > 0 {
		if flags.profileID != "" {
			return filter, errors.New("choose a profile name or --profile-id")
		}
		err := store.With(ctx, args[0], func(p profiles.Profile) error { s, err := p.Load(); filter.ProfileID = s.ID; return err })
		if err != nil {
			return filter, err
		}
	}
	if flags.from != "" || flags.until != "" {
		if flags.from == "" || flags.until == "" {
			return filter, errors.New("custom ranges require both --from and --until")
		}
		filter.From, err = time.Parse(time.RFC3339, flags.from)
		if err != nil {
			return filter, err
		}
		filter.Until, err = time.Parse(time.RFC3339, flags.until)
		if err != nil {
			return filter, err
		}
		filter.From = filter.From.UTC()
		filter.Until = filter.Until.UTC()
	}
	return filter, filter.Validate()
}
func addHistoryFlags(cmd *cobra.Command, flags *historyFlags, persistent bool) {
	fs := cmd.Flags()
	if persistent {
		fs = cmd.PersistentFlags()
	}
	fs.StringVar(&flags.rangeValue, "range", "24h", "Local history range, e.g. 1h, 6h, 24h, 7d, 30d, 90d")
	fs.StringVar(&flags.from, "from", "", "Custom range start (RFC3339)")
	fs.StringVar(&flags.until, "until", "", "Custom range end (RFC3339)")
	fs.StringVar(&flags.profileID, "profile-id", "", "Stable profile ID, including archived history")
	fs.StringVar(&flags.groupID, "group-id", "", "Stable quota group key from history series")
	fs.StringVar(&flags.bucketID, "bucket-id", "", "Compatible quota bucket key from history series")
	fs.BoolVar(&flags.json, "json", false, "Machine-readable JSON without provider calls")
	fs.IntVar(&flags.limit, "limit", 1000, "Maximum displayed samples (up to 500000)")
}
func (c *settings) historyCommand() *cobra.Command {
	flags := historyFlags{}
	command := &cobra.Command{Use: "history [profile]", Short: "Read local quota observations (never queries agy)", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		svc, _, err := c.localHistory(cmd)
		if err != nil {
			return err
		}
		defer closeHistory(cmd, svc)
		ctx, cancel := context.WithTimeout(cmd.Context(), c.timeout)
		defer cancel()
		filter, err := historyFilter(ctx, svc.Store, args, flags)
		if err != nil {
			return err
		}
		repo, err := svc.History.Repository(ctx)
		if err != nil {
			return err
		}
		rows := []history.Point{}
		err = repo.Walk(ctx, filter, func(p history.Point) error { rows = append(rows, p); return nil })
		truncated := errors.Is(err, history.ErrTruncated)
		if err != nil && !truncated {
			return err
		}
		if flags.json {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(struct {
				Schema    int             `json:"schema_version"`
				Truncated bool            `json:"truncated"`
				Samples   []history.Point `json:"samples"`
			}{1, truncated, rows})
		}
		for _, p := range rows {
			remaining := "N/A"
			if p.Fraction != nil {
				remaining = fmt.Sprintf("%.1f%%", *p.Fraction*100)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s  %s  %s / %s  %s\n", p.At.UTC().Format(time.RFC3339), p.ProfileName, p.Group, p.Bucket, remaining)
		}
		if len(rows) == 0 {
			fmt.Fprintln(cmd.OutOrStdout(), "No observations in this local history range.")
		}
		if truncated {
			fmt.Fprintln(cmd.ErrOrStderr(), "History display truncated; refine the range, increase --limit, or export.")
		}
		return nil
	}}
	addHistoryFlags(command, &flags, true)
	command.AddCommand(&cobra.Command{Use: "series [profile]", Short: "List local profile/group/bucket identifiers", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		svc, _, err := c.localHistory(cmd)
		if err != nil {
			return err
		}
		defer closeHistory(cmd, svc)
		ctx, cancel := context.WithTimeout(cmd.Context(), c.timeout)
		defer cancel()
		f, err := historyFilter(ctx, svc.Store, args, flags)
		if err != nil {
			return err
		}
		repo, err := svc.History.Repository(ctx)
		if err != nil {
			return err
		}
		list, err := repo.Series(ctx, f.ProfileID)
		if err != nil {
			return err
		}
		if flags.json {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(list)
		}
		for _, s := range list {
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s | %s %s | %s %s\n", s.ProfileID, s.ProfileName, s.GroupID, s.Group, s.BucketID, s.Bucket)
		}
		return nil
	}})
	command.AddCommand(&cobra.Command{Use: "stats", Short: "Show actual local database size/counts, including archived profiles", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		svc, _, err := c.localHistory(cmd)
		if err != nil {
			return err
		}
		defer closeHistory(cmd, svc)
		ctx, cancel := context.WithTimeout(cmd.Context(), c.timeout)
		defer cancel()
		repo, err := svc.History.Repository(ctx)
		if err != nil {
			return err
		}
		stats, err := repo.Stats(ctx)
		if err != nil {
			return err
		}
		if flags.json {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(stats)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Database: %d bytes; WAL: %d bytes\nObservations: %d; Samples: %d\n", stats.DatabaseBytes, stats.WALBytes, stats.Observations, stats.Samples)
		for _, p := range stats.Profiles {
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s: %d observations, %d samples, archived=%t\n", p.ID, p.Name, p.Observations, p.Samples, p.Archived)
		}
		return nil
	}})
	var yes, all bool
	clear := &cobra.Command{Use: "clear [profile]", Short: "Delete local history only; requires --yes and a profile or --all", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if !yes {
			return errors.New("add --yes to confirm history deletion; SQLite logical deletion is not secure forensic erasure")
		}
		if all && (len(args) > 0 || flags.profileID != "") {
			return errors.New("choose a profile or --all")
		}
		if !all && len(args) == 0 && flags.profileID == "" {
			return errors.New("specify a profile or explicitly use --all")
		}
		svc, _, err := c.localHistory(cmd)
		if err != nil {
			return err
		}
		defer closeHistory(cmd, svc)
		ctx, cancel := context.WithTimeout(cmd.Context(), c.timeout)
		defer cancel()
		f, err := historyFilter(ctx, svc.Store, args, flags)
		if err != nil {
			return err
		}
		if err := svc.History.Clear(ctx, f.ProfileID); err != nil {
			return err
		}
		if flags.json {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]any{"cleared": true, "profile_id": f.ProfileID, "credentials_changed": false})
		}
		fmt.Fprintln(cmd.OutOrStdout(), "History cleared. Profiles and credentials were not changed. Logical deletion is not forensic erasure.")
		return nil
	}}
	clear.Flags().BoolVar(&yes, "yes", false, "Confirm irreversible logical history deletion")
	clear.Flags().BoolVar(&all, "all", false, "Explicitly clear history for all accounts")
	command.AddCommand(clear)
	var format, out, kind string
	var overwrite bool
	export := &cobra.Command{Use: "export [profile]", Short: "Atomically export local history into the private exports directory", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		svc, prefs, err := c.localHistory(cmd)
		if err != nil {
			return err
		}
		defer closeHistory(cmd, svc)
		ctx, cancel := context.WithTimeout(cmd.Context(), max(c.timeout, 30*time.Second))
		defer cancel()
		f, err := historyFilter(ctx, svc.Store, args, flags)
		if err != nil {
			return err
		}
		repo, err := svc.History.Repository(ctx)
		if err != nil {
			return err
		}
		if format != "csv" && format != "json" {
			return errors.New("format must be csv or json")
		}
		if kind != "samples" && kind != "events" && kind != "summary" {
			return errors.New("kind must be samples, events or summary")
		}
		if out == "" {
			out = "history-" + time.Now().UTC().Format("20060102-150405.000000000") + "." + format
		}
		path, err := svc.Store.ExportFile(ctx, out, overwrite, func(w io.Writer) error {
			if kind == "samples" {
				return history.Export(ctx, repo, f, format, w)
			}
			if f.ProfileID == "" || f.GroupID == "" || f.BucketID == "" {
				return errors.New("event/summary export requires --profile-id (or profile), --group-id and --bucket-id")
			}
			f.Limit = 0
			r, err := analytics.Analyze(ctx, repo, f, analytics.Options{Forecast: prefs.History.Forecast})
			if err != nil {
				return err
			}
			return analytics.ExportReport(w, r, kind, format)
		})
		if err != nil {
			return err
		}
		if flags.json {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]any{"path": path, "format": format, "kind": kind})
		}
		fmt.Fprintln(cmd.OutOrStdout(), path)
		return nil
	}}
	export.Flags().StringVar(&format, "format", "csv", "csv or json")
	export.Flags().StringVar(&out, "out", "", "Simple output filename or path inside the private exports directory")
	export.Flags().StringVar(&kind, "kind", "samples", "samples, events or summary")
	export.Flags().BoolVar(&overwrite, "overwrite", false, "Explicitly confirm overwriting an existing export")
	command.AddCommand(export)
	command.AddCommand(c.historySettings(&flags))
	var cleanup, vacuum, check bool
	maintenance := &cobra.Command{Use: "maintenance", Short: "Explicit local retention cleanup, checkpoint, integrity check or VACUUM", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		svc, prefs, err := c.localHistory(cmd)
		if err != nil {
			return err
		}
		defer closeHistory(cmd, svc)
		ctx, cancel := context.WithTimeout(cmd.Context(), c.timeout)
		defer cancel()
		repo, err := svc.History.Repository(ctx)
		if err != nil {
			return err
		}
		var removed int64
		if cleanup {
			removed, err = repo.Cleanup(ctx, prefs.History.RetentionDays, time.Now().UTC())
			if err != nil {
				return err
			}
		}
		if check {
			if err := repo.Check(ctx); err != nil {
				return err
			}
		}
		if err := repo.Maintain(ctx, vacuum); err != nil {
			return err
		}
		if flags.json {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]any{"removed_observations": removed, "vacuum": vacuum, "integrity_checked": check})
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Maintenance complete; %d old observations removed.\n", removed)
		return nil
	}}
	maintenance.Flags().BoolVar(&cleanup, "cleanup", false, "Apply the saved retention policy")
	maintenance.Flags().BoolVar(&vacuum, "vacuum", false, "Explicitly reclaim free pages; may take time")
	maintenance.Flags().BoolVar(&check, "check", false, "Run SQLite full integrity_check")
	command.AddCommand(maintenance)
	return command
}
func (c *settings) historySettings(flags *historyFlags) *cobra.Command {
	var enabled, forecast bool
	var retention int
	var defaultRange string
	cmd := &cobra.Command{Use: "settings", Short: "Read or explicitly change private History settings", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		svc, prefs, err := c.localHistory(cmd)
		if err != nil {
			return err
		}
		defer closeHistory(cmd, svc)
		changed := false
		if cmd.Flags().Changed("enabled") {
			prefs.History.Enabled = enabled
			changed = true
		}
		if cmd.Flags().Changed("retention") {
			prefs.History.RetentionDays = retention
			changed = true
		}
		if cmd.Flags().Changed("forecast") {
			prefs.History.Forecast = forecast
			changed = true
		}
		if cmd.Flags().Changed("default-range") {
			duration, err := historyRange(defaultRange)
			if err != nil {
				return err
			}
			prefs.History.DefaultRange = duration
			changed = true
		}
		if err := prefs.History.Validate(); err != nil {
			return err
		}
		if changed {
			if err := svc.SaveDashboardSettings(cmd.Context(), prefs); err != nil {
				return err
			}
		}
		if flags.json {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(prefs.History)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "History enabled: %t\nRetention: %d days (0 = explicit unlimited)\nDefault range: %s\nForecast: %t\n", prefs.History.Enabled, prefs.History.RetentionDays, prefs.History.DefaultRange, prefs.History.Forecast)
		return nil
	}}
	cmd.Flags().BoolVar(&enabled, "enabled", false, "Explicitly enable/disable new observations")
	cmd.Flags().BoolVar(&forecast, "forecast", true, "Enable/disable estimated depletion")
	cmd.Flags().IntVar(&retention, "retention", 30, "7, 30, 90, 180, 365 days or explicit 0 for unlimited")
	cmd.Flags().StringVar(&defaultRange, "default-range", "24h", "Default Analytics range")
	return cmd
}
func (c *settings) analyticsCommand() *cobra.Command {
	flags := historyFlags{}
	var forecast bool
	var compare []string
	cmd := &cobra.Command{Use: "analytics <profile>", Short: "Analyze independent quota buckets from local history", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 && flags.profileID == "" {
			return errors.New("select a profile or --profile-id")
		}
		svc, prefs, err := c.localHistory(cmd)
		if err != nil {
			return err
		}
		defer closeHistory(cmd, svc)
		ctx, cancel := context.WithTimeout(cmd.Context(), c.timeout)
		defer cancel()
		filter, err := historyFilter(ctx, svc.Store, args, flags)
		if err != nil {
			return err
		}
		filter.Limit = 0
		repo, err := svc.History.Repository(ctx)
		if err != nil {
			return err
		}
		series, err := repo.Series(ctx, filter.ProfileID)
		if err != nil {
			return err
		}
		reports := []analytics.Report{}
		seen := map[string]bool{}
		useForecast := prefs.History.Forecast
		if cmd.Flags().Changed("forecast") {
			useForecast = forecast
		}
		for _, s := range series {
			if filter.GroupID != "" && s.GroupID != filter.GroupID {
				continue
			}
			if filter.BucketID != "" && s.BucketID != filter.BucketID {
				continue
			}
			id := s.GroupID + s.BucketID
			if seen[id] {
				continue
			}
			seen[id] = true
			if len(reports) >= 128 {
				return errors.New("too many analytics series; filter by group/bucket")
			}
			f := filter
			f.GroupID, f.BucketID = s.GroupID, s.BucketID
			r, err := analytics.Analyze(ctx, repo, f, analytics.Options{Forecast: useForecast})
			if err != nil {
				return err
			}
			reports = append(reports, r)
		}
		if len(compare) > 2 {
			return errors.New("compare at most two additional accounts")
		}
		if len(compare) > 0 && len(reports) != 1 {
			return errors.New("comparison requires one selected --group-id and --bucket-id")
		}
		for _, name := range compare {
			f, err := historyFilter(ctx, svc.Store, []string{name}, historyFlags{rangeValue: flags.rangeValue, from: flags.from, until: flags.until, groupID: reports[0].GroupID, bucketID: reports[0].BucketID})
			if err != nil {
				return err
			}
			r, err := analytics.Analyze(ctx, repo, f, analytics.Options{})
			if err != nil {
				return err
			}
			reports = append(reports, r)
		}
		if flags.json {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(struct {
				Schema  int                `json:"schema_version"`
				Reports []analytics.Report `json:"reports"`
			}{1, reports})
		}
		if len(reports) == 0 {
			fmt.Fprintln(cmd.OutOrStdout(), "Insufficient data: no matching local observations.")
		}
		for _, r := range reports {
			remaining, decrease, estimate := "N/A", "N/A", "Insufficient data"
			if r.Summary.Current != nil {
				remaining = fmt.Sprintf("%.1f%%", *r.Summary.Current*100)
			}
			if r.Summary.ObservedDecreasePP != nil {
				decrease = fmt.Sprintf("%.2f pp", *r.Summary.ObservedDecreasePP)
			}
			if r.Forecast.At != nil {
				estimate = fmt.Sprintf("~%.1fh (%s confidence)", *r.Forecast.Hours, r.Forecast.Confidence)
				if r.Forecast.ResetBeforeDepletion {
					estimate += "; provider reset precedes estimate"
				}
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s | %s / %s\nRemaining: %s; observed decrease: %s; observations: %d\nCoverage: %.1f%%; gaps: %d; observed resets: %d\nEstimated depletion: %s\n", r.ProfileName, r.Group, r.Bucket, remaining, decrease, r.Summary.Count, r.Quality.Coverage*100, r.Quality.Gaps, r.Summary.ResetCount, estimate)
		}
		fmt.Fprintln(cmd.OutOrStdout(), "Quota decreases are percentage points, not tokens or requests. Forecasts are estimates, not guarantees.")
		return nil
	}}
	addHistoryFlags(cmd, &flags, false)
	cmd.Flags().BoolVar(&forecast, "forecast", true, "Allow recent-window depletion estimates")
	cmd.Flags().StringSliceVar(&compare, "compare", nil, "At most two named accounts with the same compatible bucket")
	return cmd
}
