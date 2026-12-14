package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"gravityquota/internal/agy"
	"gravityquota/internal/buildinfo"
	"gravityquota/internal/dashboard"
	"gravityquota/internal/history"
	"gravityquota/internal/profiles"
)

func main() {
	explorerLaunch, err := prepareLaunch()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	if err == nil {
		err = rootCommand().ExecuteContext(ctx)
	}
	stop()
	if err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, err)
		if explorerLaunch {
			waitForClose()
		}
		os.Exit(1)
	}
}

func rootCommand() *cobra.Command {
	cfg := settings{}
	root := &cobra.Command{
		Use:           "gq",
		Short:         "GravityQuota — quota monitor for isolated Antigravity profiles",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       buildinfo.Current().Version,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := cfg.validate(); err != nil {
				return err
			}
			return dashboard.Manage(cmd.Context(), dashboard.ManagementOptions{
				Root: cfg.root, Binary: cfg.binary, Timeout: cfg.timeout, TTL: cfg.ttl, Workers: cfg.workers,
			})
		},
	}
	flags := root.PersistentFlags()
	flags.StringVar(&cfg.binary, "agy", "", "Absolute path to the official Antigravity CLI")
	flags.StringVar(&cfg.root, "data-dir", "", "Private profile directory (default: %LOCALAPPDATA%\\GravityQuota)")
	flags.DurationVar(&cfg.timeout, "timeout", 30*time.Second, "Timeout per quota request")
	flags.DurationVar(&cfg.ttl, "cache-ttl", 15*time.Second, "Maximum age for a cache hit")
	flags.IntVar(&cfg.workers, "concurrency", 2, "Maximum simultaneous requests per gq process")
	probe := &cobra.Command{
		Use:   "probe",
		Short: "Inspect the JSON schema returned by the active Antigravity session",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cfg.timeout <= 0 {
				return fmt.Errorf("--timeout must be positive")
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), cfg.timeout)
			defer cancel()
			result, err := agy.Probe(ctx, cfg.binary)
			if err != nil {
				return err
			}
			encoder := json.NewEncoder(cmd.OutOrStdout())
			encoder.SetIndent("", "  ")
			return encoder.Encode(result)
		},
	}
	root.AddCommand(probe, cfg.add(), cfg.remove(), cfg.list(), cfg.login(), cfg.migrate(), cfg.quota(false), cfg.quota(true), cfg.watch(), cfg.doctor())
	root.AddCommand(versionCommand())
	root.AddCommand(cfg.historyCommand(), cfg.analyticsCommand())
	root.AddCommand(cfg.alertsCommand(), cfg.trayCommand())

	return root
}

type settings struct {
	binary, root string
	timeout, ttl time.Duration
	workers      int
}

func (c *settings) validate() error {
	if c.timeout <= 0 || c.ttl < 0 || c.workers < 1 || c.workers > 32 {
		return errors.New("require a positive timeout, a nonnegative cache TTL and concurrency between 1 and 32")
	}
	return nil
}

func (c *settings) open(ctx context.Context) (profiles.Service, string, error) {
	if err := c.validate(); err != nil {
		return profiles.Service{}, "", err
	}
	store, err := profiles.Open(c.root)
	if err != nil {
		return profiles.Service{}, "", err
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	client, agyVersion, err := agy.Ready(ctx, c.binary)
	preferences, configErr := store.LoadDashboardSettings(ctx)
	config := history.DefaultConfig(false)
	if configErr == nil {
		config = preferences.History
	}
	return profiles.Service{Store: store, Client: client, Timeout: c.timeout, TTL: c.ttl, Workers: c.workers, History: store.HistoryManager(config, agyVersion)}, agyVersion, err
}

func (c *settings) modify(cmd *cobra.Command, use func(context.Context, profiles.Store) error) error {
	if c.timeout <= 0 {
		return errors.New("--timeout must be positive")
	}
	store, err := profiles.Open(c.root)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(cmd.Context(), c.timeout)
	defer cancel()
	return use(ctx, store)
}

func (c *settings) add() *cobra.Command {
	return &cobra.Command{
		Use: "add <profile>", Short: "Create an empty private profile", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return c.modify(cmd, func(ctx context.Context, store profiles.Store) error {
				if err := store.Add(ctx, args[0]); err != nil {
					return err
				}
				_, err := fmt.Fprintln(cmd.OutOrStdout(), "Profile created. Run gq login "+args[0]+" to sign in.")
				return err
			})
		},
	}
}

func (c *settings) remove() *cobra.Command {
	var yes, retainHistory bool
	cmd := &cobra.Command{
		Use: "remove <profile>", Short: "Delete a profile and its local session", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !yes {
				return errors.New("add --yes to confirm deletion of the local profile, session and cache")
			}
			return c.modify(cmd, func(ctx context.Context, store profiles.Store) error {
				preferences, err := store.LoadDashboardSettings(ctx)
				if err != nil {
					return err
				}
				svc := profiles.Service{Store: store, History: store.HistoryManager(preferences.History, "")}
				defer closeHistory(cmd, svc)
				return svc.RemoveWithHistory(ctx, args[0], retainHistory)
			})
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Confirm local profile and associated history deletion")
	cmd.Flags().BoolVar(&retainHistory, "retain-history", false, "Explicitly retain archived quota history after deleting the profile")
	return cmd
}

func (c *settings) list() *cobra.Command {
	return &cobra.Command{
		Use: "list", Short: "List managed profiles", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return c.modify(cmd, func(ctx context.Context, store profiles.Store) error {
				names, err := store.List(ctx)
				if err != nil {
					return err
				}
				for _, name := range names {
					if _, err := fmt.Fprintln(cmd.OutOrStdout(), name); err != nil {
						return err
					}
				}
				return nil
			})
		},
	}
}

func (c *settings) login() *cobra.Command {
	var loginTimeout time.Duration
	cmd := &cobra.Command{
		Use: "login <profile>", Short: "Sign in with Google through the official agy CLI", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if loginTimeout <= 0 {
				return errors.New("--login-timeout must be positive")
			}
			svc, _, err := c.open(cmd.Context())
			if err != nil {
				return err
			}
			defer closeHistory(cmd, svc)
			fmt.Fprintln(cmd.ErrOrStderr(), "Complete Google sign-in in your browser. Press Ctrl+C to cancel.")
			ctx, cancel := context.WithTimeout(cmd.Context(), loginTimeout)
			defer cancel()
			result, err := svc.SignIn(ctx, args[0], nil)
			if err != nil {
				return err
			}
			if result.Error != "" {
				fmt.Fprintln(cmd.ErrOrStderr(), "Signed in. Could not refresh quota.")
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), "Verified isolated session for "+args[0]+".")
			return err
		},
	}
	cmd.Flags().DurationVar(&loginTimeout, "login-timeout", 10*time.Minute, "Maximum duration for Google sign-in")
	return cmd
}

func (c *settings) migrate() *cobra.Command {
	var from string
	cmd := &cobra.Command{
		Use: "migrate <profile> [profile ...]", Short: "Import and verify profiles from an existing data directory",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, names []string) error {
			if from == "" {
				return errors.New("supply the absolute source directory with --from")
			}
			source, err := profiles.OpenExisting(from)
			if err != nil {
				return fmt.Errorf("open migration source: %w", err)
			}
			svc, _, err := c.open(cmd.Context())
			if err != nil {
				return err
			}
			defer closeHistory(cmd, svc)
			ctx, cancel := context.WithTimeout(cmd.Context(), c.timeout)
			defer cancel()
			if err := svc.MigrateFrom(ctx, source, names); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Profiles available at the destination: %s. Source profiles retained.\n", strings.Join(names, ", "))
			return err
		},
	}
	cmd.Flags().StringVar(&from, "from", "", "Absolute path to the existing GravityQuota data directory")
	return cmd
}

func (c *settings) quota(force bool) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use: "quota [profile ...]", Short: "Display quota and reset times",
		RunE: func(cmd *cobra.Command, names []string) error {
			svc, _, err := c.open(cmd.Context())
			if err != nil {
				return err
			}
			defer closeHistory(cmd, svc)
			results, err := svc.Query(cmd.Context(), names, force)
			if err != nil {
				return err
			}
			return outputResults(cmd, results, asJSON)
		},
	}
	if force {
		cmd.Use = "refresh [profile ...]"
		cmd.Short = "Request fresh quota for the selected profiles"
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Write machine-readable results")
	return cmd
}

func outputResults(cmd *cobra.Command, results []profiles.Result, asJSON bool) error {
	var err error
	if asJSON {
		encoder := json.NewEncoder(cmd.OutOrStdout())
		encoder.SetIndent("", "  ")
		err = encoder.Encode(results)
	} else {
		err = dashboard.Print(cmd.OutOrStdout(), results)
	}
	if err != nil {
		return err
	}
	for _, result := range results {
		if result.Error != "" {
			return errors.New("one or more quota requests failed")
		}
	}
	return nil
}

func (c *settings) watch() *cobra.Command {
	var interval time.Duration
	cmd := &cobra.Command{
		Use: "watch [profile ...]", Short: "Monitor profiles in the terminal",
		RunE: func(cmd *cobra.Command, names []string) error {
			if interval < 5*time.Second {
				return errors.New("--interval must be at least 5s")
			}
			svc, agyVersion, err := c.open(cmd.Context())
			if err != nil {
				return err
			}
			defer closeHistory(cmd, svc)
			return dashboard.Watch(cmd.Context(), svc, names, interval, agyVersion)
		},
	}
	cmd.Flags().DurationVar(&interval, "interval", profiles.DefaultRefreshInterval, "Time between automatic refresh cycles")
	return cmd
}

func (c *settings) doctor() *cobra.Command {
	var live bool
	cmd := &cobra.Command{
		Use: "doctor", Short: "Check the CLI, profile ACLs and session status", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			svc, agyVersion, err := c.open(cmd.Context())
			if err != nil {
				return err
			}
			defer closeHistory(cmd, svc)
			fmt.Fprintf(cmd.OutOrStdout(), "gq %s · agy %s\nProtected Windows profile directory: %s\n", buildinfo.Current().Version, agyVersion, svc.Root)
			names, err := svc.List(cmd.Context())
			if err != nil {
				return err
			}
			var failed bool
			for _, name := range names {
				ctx, cancel := context.WithTimeout(cmd.Context(), c.timeout)
				err := svc.With(ctx, name, func(p profiles.Profile) error {
					stamp, err := p.CheckSession()
					if err != nil {
						return err
					}
					state, err := p.Load()
					switch {
					case err != nil:
						return err
					case stamp == "" || state.Binding == "" || state.NeedsLogin && stamp == state.SessionStamp:
						fmt.Fprintf(cmd.OutOrStdout(), "%s: sign-in needed\n", name)
					default:
						fmt.Fprintf(cmd.OutOrStdout(), "%s: protected session and account binding present\n", name)
					}
					return nil
				})
				cancel()
				if err != nil {
					fmt.Fprintf(cmd.OutOrStdout(), "%s: %v\n", name, err)
					failed = true
				}
			}
			if failed {
				return errors.New("one or more profiles failed the local checks")
			}
			if live {
				results, err := svc.Query(cmd.Context(), names, true)
				if err != nil {
					return err
				}
				return outputResults(cmd, results, false)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&live, "live", false, "Also verify the current account and quota with agy")
	return cmd
}
