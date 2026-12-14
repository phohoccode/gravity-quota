// Package tray implements the Windows System Tray background monitor for GravityQuota.
package tray

import (
	"fmt"
	"math"
	"strings"
	"time"

	"gravityquota/internal/alerts"
	"gravityquota/internal/profiles"
)

// StatusLevel determines the dynamic tray icon color.
type StatusLevel int

const (
	StatusUnknown StatusLevel = iota
	StatusHealthy
	StatusWarning
	StatusCritical
)

// Options configures a gq tray session.
type Options struct {
	Root       string
	Binary     string
	Account    string
	Timeout    time.Duration
	TTL        time.Duration
	Workers    int
	Detach     bool
	Notifier   alerts.Notifier
	Executable string
}

// ComputeStatus derives the overall icon color and concise Windows tray tooltip (<= 126 runes).
// When focus matches an account in results, the icon color and 2-line tooltip reflect that
// specific account (line 1: account name/status, line 2: per-model-group percentages).
// Otherwise it falls back to summarizing all accounts.
func ComputeStatus(results []profiles.Result, alertCfg alerts.Config, focus string, now time.Time) (StatusLevel, string) {
	if len(results) == 0 {
		return StatusUnknown, "GravityQuota · No accounts configured"
	}

	lowThreshold := float64(alertCfg.LowThreshold) / 100.0
	if lowThreshold <= 0 {
		lowThreshold = 0.20
	}

	if focus != "" {
		for _, r := range results {
			if strings.EqualFold(r.Name, focus) {
				return computeFocusedStatus(r, alertCfg, lowThreshold, now)
			}
		}
	}

	var needsLogin []string
	lowestFrac := 2.0
	lowestName := ""
	hasData := false

	for _, r := range results {
		if r.NeedsLogin {
			needsLogin = append(needsLogin, r.Name)
			continue
		}
		if r.Snapshot == nil {
			continue
		}
		for _, g := range r.Snapshot.Groups {
			for _, b := range g.Buckets {
				if b.Disabled || b.Fraction == nil {
					continue
				}
				f := *b.Fraction
				if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f > 1 {
					continue
				}
				hasData = true
				if f < lowestFrac {
					lowestFrac = f
					lowestName = r.Name
				}
			}
		}
	}

	level := StatusUnknown
	switch {
	case len(needsLogin) > 0 || (hasData && lowestFrac <= 0.0001):
		level = StatusCritical
	case hasData && lowestFrac <= lowThreshold+1e-9:
		level = StatusWarning
	case hasData:
		level = StatusHealthy
	}

	header := fmt.Sprintf("GravityQuota · %d accts", len(results))
	if len(results) == 1 {
		header = "GravityQuota · 1 acct"
	}
	if !alertCfg.Enabled {
		header += " · Alerts off"
	} else if alertCfg.IsMuted(now) {
		header += " · " + alertCfg.StatusLabel(now)
	}

	var detail string
	if len(needsLogin) > 0 {
		detail = "Sign in: " + strings.Join(needsLogin, ", ")
	} else if hasData {
		pct := int(math.Round(lowestFrac * 100))
		detail = fmt.Sprintf("Lowest: %s %d%%", lowestName, pct)
	} else {
		detail = "Waiting for quota"
	}

	return level, truncateRunes(header+"\n"+detail, 126)
}

func computeFocusedStatus(r profiles.Result, alertCfg alerts.Config, lowThreshold float64, now time.Time) (StatusLevel, string) {
	line1 := "GravityQuota · " + r.Name
	if !alertCfg.Enabled {
		line1 += " · Alerts off"
	} else if alertCfg.IsMuted(now) {
		line1 += " · " + alertCfg.StatusLabel(now)
	}

	if r.NeedsLogin {
		return StatusCritical, truncateRunes(line1+"\nSign-in required", 126)
	}
	if r.Snapshot == nil {
		detail := "Waiting for quota"
		if r.Error != "" {
			detail = "Unavailable"
		}
		return StatusUnknown, truncateRunes(line1+"\n"+detail, 126)
	}

	lowestFrac := 2.0
	hasData := false
	groupParts := make([]string, 0, len(r.Snapshot.Groups))

	for _, g := range r.Snapshot.Groups {
		gLow := 2.0
		gHas := false
		for _, b := range g.Buckets {
			if b.Disabled || b.Fraction == nil {
				continue
			}
			f := *b.Fraction
			if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f > 1 {
				continue
			}
			hasData = true
			gHas = true
			if f < lowestFrac {
				lowestFrac = f
			}
			if f < gLow {
				gLow = f
			}
		}
		if gHas {
			groupParts = append(groupParts, fmt.Sprintf("%s: %d%%", compactGroupLabel(g.Name), int(math.Round(gLow*100))))
		}
	}

	if !hasData {
		return StatusUnknown, truncateRunes(line1+"\nWaiting for quota", 126)
	}

	level := StatusHealthy
	switch {
	case lowestFrac <= 0.0001:
		level = StatusCritical
	case lowestFrac <= lowThreshold+1e-9:
		level = StatusWarning
	}

	return level, truncateRunes(line1+"\n"+strings.Join(groupParts, " · "), 126)
}

func compactGroupLabel(name string) string {
	s := strings.TrimSpace(name)
	if s == "" {
		return "Quota"
	}
	lower := strings.ToLower(s)
	switch {
	case strings.Contains(lower, "claude") && strings.Contains(lower, "gpt"):
		return "Claude/GPT"
	case strings.HasPrefix(lower, "gemini"):
		return "Gemini"
	case strings.HasPrefix(lower, "claude"):
		return "Claude"
	}
	s = strings.TrimSuffix(s, " Models")
	s = strings.TrimSuffix(s, " models")
	return truncateRunes(s, 18)
}

func truncateRunes(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	if maxRunes <= 1 {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-1]) + "…"
}
