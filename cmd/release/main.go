// Command release prepares offline product metadata for the release pipeline.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gravityquota/internal/buildinfo"
	"gravityquota/internal/release"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run() error {
	out := flag.String("out", "", "output directory")
	version := flag.String("version", buildinfo.Current().Version, "actual approved version")
	channel := flag.String("channel", "development", "build channel, not stability certification")
	commit := flag.String("commit", "unknown", "git commit or unknown")
	date := flag.String("date", "unknown", "UTC RFC3339 date or unknown")
	icon := flag.String("icon", "", "owner-approved multi-size ICO")
	validateIcon := flag.String("validate-icon", "", "validate an extracted ICO and exit")
	flag.Parse()
	if *validateIcon != "" {
		return release.ValidateIcon(*validateIcon)
	}
	if *out == "" {
		return fmt.Errorf("-out is required")
	}
	switch *channel {
	case "development", "preview", "release":
	default:
		return fmt.Errorf("unsupported build channel")
	}
	if *date != "unknown" {
		t, err := time.Parse(time.RFC3339, *date)
		if err != nil || t.Location() != time.UTC {
			return fmt.Errorf("build date must be RFC3339 UTC")
		}
	}
	info := buildinfo.Current()
	info.Version = *version
	info.BuildChannel = *channel
	info.GitCommit = *commit
	info.BuildDate = *date
	info.TargetOS = "windows"
	info.TargetArchitecture = "amd64"
	resources, err := release.Resources(info, *icon)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0755); err != nil {
		return err
	}
	if err := release.WriteJSON(filepath.Join(*out, "buildinfo.json"), info); err != nil {
		return err
	}
	if err := release.WriteJSON(filepath.Join(*out, "winres.json"), resources); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(*out, "resource-tool.txt"), []byte(release.ResourceTool), 0644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(*out, "COPYRIGHT"), []byte(info.Copyright+"\n\nApplies to contributions and assets lawfully owned by phohoccode.\nThird-party components retain their own copyright and licenses.\nThis notice is not a copyright registration certificate.\n"), 0644)
}
