//go:build !windows

package dashboard

func captureTerminalFocus() func() { return nil }
