// Package alerts evaluates quota state transitions and dispatches desktop notifications.
package alerts

import (
	"errors"
	"fmt"
	"time"
)

// ThresholdOptions lists the supported low-quota percentage presets for UI cycling.
var ThresholdOptions = []int{10, 15, 20, 30}

// Config controls desktop alert behavior and persists in dashboard.json.
type Config struct {
	Enabled      bool      `json:"enabled"`
	LowThreshold int       `json:"low_threshold_percent"`
	NotifyReset  bool      `json:"notify_reset"`
	NotifyAuth   bool      `json:"notify_auth"`
	MutedUntil   time.Time `json:"muted_until,omitzero"`
}

// DefaultConfig returns the default alert configuration (enabled on new installs and upgrades).
func DefaultConfig() Config {
	return Config{
		Enabled:      true,
		LowThreshold: 20,
		NotifyReset:  true,
		NotifyAuth:   true,
	}
}

// Validate checks that the alert configuration uses valid bounds.
func (c Config) Validate() error {
	if c.LowThreshold < 1 || c.LowThreshold > 99 {
		return errors.New("alert low threshold must be between 1 and 99 percent")
	}
	return nil
}

// IsMuted reports whether alerts are temporarily muted at now.
func (c Config) IsMuted(now time.Time) bool {
	return !c.MutedUntil.IsZero() && now.Before(c.MutedUntil)
}

// Active reports whether alerts should dispatch notifications at now.
func (c Config) Active(now time.Time) bool {
	return c.Enabled && !c.IsMuted(now)
}

// StatusLabel returns a concise human-readable status string.
func (c Config) StatusLabel(now time.Time) string {
	if !c.Enabled {
		return "Disabled"
	}
	if c.IsMuted(now) {
		remaining := c.MutedUntil.Sub(now).Round(time.Minute)
		if remaining < time.Minute {
			remaining = time.Minute
		}
		return fmt.Sprintf("Muted (%s)", formatCompactDuration(remaining))
	}
	return "Enabled"
}

func formatCompactDuration(d time.Duration) string {
	if d >= 24*time.Hour {
		hours := int(d / time.Hour)
		if hours%24 == 0 {
			return fmt.Sprintf("%dd", hours/24)
		}
		return fmt.Sprintf("%dd%dh", hours/24, hours%24)
	}
	if d >= time.Hour {
		minutes := int(d/time.Minute) % 60
		if minutes == 0 {
			return fmt.Sprintf("%dh", int(d/time.Hour))
		}
		return fmt.Sprintf("%dh%dm", int(d/time.Hour), minutes)
	}
	return fmt.Sprintf("%dm", max(1, int(d/time.Minute)))
}
