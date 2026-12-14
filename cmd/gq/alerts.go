package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"gravityquota/internal/alerts"
	"gravityquota/internal/profiles"
)

func (c *settings) alertsCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "alerts",
		Short: "Configure and test local desktop quota alerts",
	}

	var asJSON bool
	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Show current desktop alert configuration",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return c.modify(cmd, func(ctx context.Context, store profiles.Store) error {
				prefs, err := store.LoadDashboardSettings(ctx)
				if err != nil {
					return err
				}
				now := time.Now()
				if asJSON {
					encoder := json.NewEncoder(cmd.OutOrStdout())
					encoder.SetIndent("", "  ")
					return encoder.Encode(struct {
						SchemaVersion int           `json:"schema_version"`
						Active        bool          `json:"active"`
						Muted         bool          `json:"muted"`
						Status        string        `json:"status"`
						Config        alerts.Config `json:"config"`
					}{
						SchemaVersion: 1,
						Active:        prefs.Alerts.Active(now),
						Muted:         prefs.Alerts.IsMuted(now),
						Status:        prefs.Alerts.StatusLabel(now),
						Config:        prefs.Alerts,
					})
				}
				fmt.Fprintf(cmd.OutOrStdout(), "Desktop alerts:     %s\n", prefs.Alerts.StatusLabel(now))
				fmt.Fprintf(cmd.OutOrStdout(), "Low quota alert:    %d%%\n", prefs.Alerts.LowThreshold)
				fmt.Fprintf(cmd.OutOrStdout(), "Quota reset alerts: %t\n", prefs.Alerts.NotifyReset)
				fmt.Fprintf(cmd.OutOrStdout(), "Sign-in alerts:     %t\n", prefs.Alerts.NotifyAuth)
				if prefs.Alerts.IsMuted(now) {
					fmt.Fprintf(cmd.OutOrStdout(), "Muted until:        %s\n", prefs.Alerts.MutedUntil.Local().Format(time.RFC3339))
				}
				return nil
			})
		},
	}
	statusCmd.Flags().BoolVar(&asJSON, "json", false, "Write machine-readable JSON")

	testCmd := &cobra.Command{
		Use:   "test",
		Short: "Send a test Windows desktop notification",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := alerts.SendToast(cmd.Context(), "GravityQuota · Test notification", "Desktop alerts are working on this device."); err != nil {
				return err
			}
			_, err := fmt.Fprintln(cmd.OutOrStdout(), "Test notification sent.")
			return err
		},
	}

	enableCmd := &cobra.Command{
		Use:   "enable",
		Short: "Enable desktop quota alerts",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return c.updateAlerts(cmd, func(cfg *alerts.Config) error {
				cfg.Enabled = true
				cfg.MutedUntil = time.Time{}
				return nil
			}, "Desktop alerts enabled.")
		},
	}

	disableCmd := &cobra.Command{
		Use:   "disable",
		Short: "Disable desktop quota alerts",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return c.updateAlerts(cmd, func(cfg *alerts.Config) error {
				cfg.Enabled = false
				return nil
			}, "Desktop alerts disabled.")
		},
	}

	muteCmd := &cobra.Command{
		Use:   "mute [duration]",
		Short: "Temporarily mute desktop alerts (default 1h)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			d := time.Hour
			if len(args) == 1 {
				var err error
				d, err = time.ParseDuration(args[0])
				if err != nil || d < time.Minute || d > 7*24*time.Hour {
					return errors.New("mute duration must be between 1m and 168h (e.g. 30m, 2h)")
				}
			}
			until := time.Now().Add(d).UTC()
			return c.updateAlerts(cmd, func(cfg *alerts.Config) error {
				cfg.MutedUntil = until
				return nil
			}, fmt.Sprintf("Desktop alerts muted until %s.", until.Local().Format("15:04")))
		},
	}

	unmuteCmd := &cobra.Command{
		Use:   "unmute",
		Short: "Clear temporary alert mute",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return c.updateAlerts(cmd, func(cfg *alerts.Config) error {
				cfg.MutedUntil = time.Time{}
				return nil
			}, "Desktop alerts unmuted.")
		},
	}

	var threshold int
	var notifyReset, notifyAuth bool
	configCmd := &cobra.Command{
		Use:   "config",
		Short: "Update desktop alert thresholds and triggers",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			changed := cmd.Flags().Changed("threshold") || cmd.Flags().Changed("reset") || cmd.Flags().Changed("auth")
			if !changed {
				return errors.New("specify at least one flag: --threshold, --reset, or --auth")
			}
			return c.updateAlerts(cmd, func(cfg *alerts.Config) error {
				if cmd.Flags().Changed("threshold") {
					cfg.LowThreshold = threshold
				}
				if cmd.Flags().Changed("reset") {
					cfg.NotifyReset = notifyReset
				}
				if cmd.Flags().Changed("auth") {
					cfg.NotifyAuth = notifyAuth
				}
				return cfg.Validate()
			}, "Alert settings updated.")
		},
	}
	configCmd.Flags().IntVar(&threshold, "threshold", 20, "Low quota warning percentage (1–99)")
	configCmd.Flags().BoolVar(&notifyReset, "reset", true, "Notify when quota resets")
	configCmd.Flags().BoolVar(&notifyAuth, "auth", true, "Notify when a profile session expires")

	root.AddCommand(statusCmd, testCmd, enableCmd, disableCmd, muteCmd, unmuteCmd, configCmd)
	return root
}

func (c *settings) updateAlerts(cmd *cobra.Command, mutate func(*alerts.Config) error, confirmation string) error {
	return c.modify(cmd, func(ctx context.Context, store profiles.Store) error {
		prefs, err := store.LoadDashboardSettings(ctx)
		if err != nil {
			return err
		}
		if err := mutate(&prefs.Alerts); err != nil {
			return err
		}
		if err := store.SaveDashboardSettings(ctx, prefs); err != nil {
			return err
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), confirmation)
		return err
	})
}
