//go:build !windows

package tray

import (
	"context"
	"errors"
)

// NotifyReload reports false on non-Windows platforms.
func NotifyReload(string) bool {
	return false
}

// LaunchDetached reports that gq tray requires Windows.
func LaunchDetached(Options) error {
	return errors.New("gq tray requires Windows")
}

// Run reports that gq tray requires Windows.
func Run(context.Context, Options) error {
	return errors.New("gq tray requires Windows")
}
