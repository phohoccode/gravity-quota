//go:build !windows

package agy

import "os/exec"

func runCommand(cmd *exec.Cmd) error { return cmd.Run() }
