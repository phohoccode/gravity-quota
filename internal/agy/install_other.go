//go:build !windows

package agy

import (
	"context"
	"errors"
)

func Install(context.Context) error {
	return errors.New("Antigravity setup in GravityQuota requires Windows")
}
