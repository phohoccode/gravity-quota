package main

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"gravityquota/internal/profiles"
	"gravityquota/internal/tray"
)

func (c *settings) trayCommand() *cobra.Command {
	var detach bool
	var account string
	cmd := &cobra.Command{
		Use:   "tray",
		Short: "Run GravityQuota in the Windows System Tray with desktop alerts",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := c.validate(); err != nil {
				return err
			}
			opts := tray.Options{
				Root:    c.root,
				Binary:  c.binary,
				Account: account,
				Timeout: c.timeout,
				TTL:     c.ttl,
				Workers: c.workers,
				Detach:  detach,
			}
			if detach {
				store, err := profiles.Open(c.root)
				if err != nil {
					return err
				}
				if account != "" {
					if settings, loadErr := store.LoadDashboardSettings(cmd.Context()); loadErr == nil {
						settings.TrayFocus = account
						_ = store.SaveDashboardSettings(cmd.Context(), settings)
					}
				}
				unlock, err := store.LockTray(cmd.Context())
				if errors.Is(err, profiles.ErrTrayRunning) && account != "" {
					tray.NotifyReload(store.Root)
					_, writeErr := fmt.Fprintf(cmd.OutOrStdout(), "Updated running GravityQuota tray focus to %s.\n", account)
					return writeErr
				}
				if err != nil {
					return err
				}
				unlock()
				if err := tray.LaunchDetached(opts); err != nil {
					return err
				}
				_, err = fmt.Fprintln(cmd.OutOrStdout(), "GravityQuota tray started in the background.")
				return err
			}
			fmt.Fprintln(cmd.ErrOrStderr(), "GravityQuota tray running in the system tray. Press Ctrl+C or right-click the tray icon to quit.")
			return tray.Run(cmd.Context(), opts)
		},
	}
	cmd.Flags().BoolVarP(&detach, "background", "d", false, "Start the tray monitor in the background without keeping a console window open")
	cmd.Flags().StringVarP(&account, "account", "a", "", "Focus tray icon color and tooltip on a specific profile")
	return cmd
}
