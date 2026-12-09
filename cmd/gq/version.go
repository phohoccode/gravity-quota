package main

import (
	"encoding/json"
	"fmt"
	"github.com/spf13/cobra"
	"gravityquota/internal/buildinfo"
)

func versionCommand() *cobra.Command {
	var jsonOutput, verbose bool
	cmd := &cobra.Command{Use: "version", Short: "Show version and product metadata", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		info := buildinfo.Current()
		if jsonOutput {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(info)
		}
		// Preserve the established one-line output for existing scripts.
		if !verbose {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", buildinfo.CommandName, info.Version)
			return err
		}
		_, err := fmt.Fprintf(cmd.OutOrStdout(), "%s v%s\nDeveloped by %s\n%s\nLicense: %s\nBuild: %s\nCommit: %s\nBuilt: %s\nPlatform: %s/%s\n", info.ProductName, info.Version, info.Developer, info.Copyright, info.License, info.BuildChannel, info.GitCommit, info.BuildDate, info.TargetOS, info.TargetArchitecture)
		return err
	}}
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Print stable product metadata JSON")
	cmd.Flags().BoolVar(&verbose, "verbose", false, "Print product and build details")
	cmd.MarkFlagsMutuallyExclusive("json", "verbose")
	return cmd
}
