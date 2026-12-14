package alerts

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

// Kind identifies the type of quota alert event.
type Kind string

const (
	KindLow   Kind = "low"
	KindEmpty Kind = "empty"
	KindReset Kind = "reset"
	KindAuth  Kind = "auth"
)

// Bucket is a normalized quota bucket observation passed into the alert engine.
type Bucket struct {
	Group    string
	Name     string
	Fraction *float64
	ResetAt  *time.Time
	Disabled bool
}

// Profile is a normalized profile observation passed into the alert engine.
type Profile struct {
	ID         string
	Name       string
	NeedsLogin bool
	HasData    bool
	Buckets    []Bucket
}

// Event is a single alert transition ready to be formatted into a desktop notification.
type Event struct {
	Kind           Kind
	ProfileID      string
	ProfileName    string
	Group          string
	Bucket         string
	Percent        int
	SuggestionName string
	SuggestionPct  int
	HasSuggestion  bool
}

// State persists previously observed quota states and dispatched cycle keys
// so multiple processes (Dashboard and Tray) never fire duplicate alerts.
type State struct {
	SchemaVersion int                     `json:"schema_version"`
	Profiles      map[string]ProfileState `json:"profiles"`
}

// ProfileState stores the last observed state for one profile.
type ProfileState struct {
	Name         string                 `json:"name"`
	Initialized  bool                   `json:"initialized"`
	NeedsLogin   bool                   `json:"needs_login"`
	AuthNotified bool                   `json:"auth_notified"`
	Buckets      map[string]BucketState `json:"buckets"`
}

// BucketState stores the last observed fraction and notification markers per bucket.
type BucketState struct {
	Initialized      bool     `json:"initialized"`
	LastFraction     *float64 `json:"last_fraction,omitempty"`
	LastResetKey     string   `json:"last_reset_key,omitempty"`
	LowNotifiedKey   string   `json:"low_notified_key,omitempty"`
	EmptyNotifiedKey string   `json:"empty_notified_key,omitempty"`
	ResetNotifiedKey string   `json:"reset_notified_key,omitempty"`
}

// NewState creates an initialized empty alert state.
func NewState() State {
	return State{
		SchemaVersion: 1,
		Profiles:      map[string]ProfileState{},
	}
}

// Evaluate compares incoming profile observations against persisted state, updates state
// in place, and returns alert events that should be dispatched right now.
//
// First observations establish a baseline without emitting alerts so startup never floods
// the user with notifications. When alerts are disabled or muted, state still tracks
// transitions so re-enabling does not fire stale historical alerts.
func Evaluate(state *State, cfg Config, now time.Time, profiles []Profile) []Event {
	if state.SchemaVersion == 0 {
		state.SchemaVersion = 1
	}
	if state.Profiles == nil {
		state.Profiles = map[string]ProfileState{}
	}
	active := cfg.Active(now)
	threshold := float64(cfg.LowThreshold) / 100.0
	var events []Event

	for _, profile := range profiles {
		id := profile.ID
		if id == "" {
			id = profile.Name
		}
		if id == "" {
			continue
		}
		ps := state.Profiles[id]
		if ps.Buckets == nil {
			ps.Buckets = map[string]BucketState{}
		}
		ps.Name = profile.Name

		if !ps.Initialized {
			ps.Initialized = true
			ps.NeedsLogin = profile.NeedsLogin
			ps.AuthNotified = profile.NeedsLogin
			if profile.HasData && !profile.NeedsLogin {
				for _, b := range profile.Buckets {
					if b.Disabled || !validFraction(b.Fraction) {
						continue
					}
					key := bucketKey(b.Group, b.Name)
					frac := *b.Fraction
					ck := cycleKey(b.ResetAt)
					bs := BucketState{
						Initialized:  true,
						LastFraction: floatPtr(frac),
						LastResetKey: ck,
					}
					if frac <= 0.0001 {
						bs.EmptyNotifiedKey = ck
						bs.LowNotifiedKey = ck
					} else if frac <= threshold+1e-9 {
						bs.LowNotifiedKey = ck
					}
					ps.Buckets[key] = bs
				}
			}
			state.Profiles[id] = ps
			continue
		}

		if profile.NeedsLogin {
			if cfg.NotifyAuth && !ps.AuthNotified {
				ps.AuthNotified = true
				if active {
					events = append(events, Event{
						Kind:        KindAuth,
						ProfileID:   id,
						ProfileName: profile.Name,
					})
				}
			}
			ps.NeedsLogin = true
			state.Profiles[id] = ps
			continue
		}

		ps.NeedsLogin = false
		ps.AuthNotified = false

		if !profile.HasData {
			state.Profiles[id] = ps
			continue
		}

		for _, b := range profile.Buckets {
			if b.Disabled || !validFraction(b.Fraction) {
				continue
			}
			key := bucketKey(b.Group, b.Name)
			frac := *b.Fraction
			ck := cycleKey(b.ResetAt)
			bs := ps.Buckets[key]

			if !bs.Initialized {
				bs = BucketState{
					Initialized:  true,
					LastFraction: floatPtr(frac),
					LastResetKey: ck,
				}
				if frac <= 0.0001 {
					bs.EmptyNotifiedKey = ck
					bs.LowNotifiedKey = ck
				} else if frac <= threshold+1e-9 {
					bs.LowNotifiedKey = ck
				}
				ps.Buckets[key] = bs
				continue
			}

			prevFrac := -1.0
			if bs.LastFraction != nil {
				prevFrac = *bs.LastFraction
			}

			// Detect quota reset (significant recovery or full restoration after usage).
			resetDetected := false
			if prevFrac >= 0 && prevFrac < 0.99 {
				if frac-prevFrac >= 0.05 || (frac >= 0.99 && prevFrac < 0.95) {
					resetDetected = true
				}
			}
			if resetDetected {
				resetMarker := ck
				if resetMarker == bs.ResetNotifiedKey {
					resetMarker = fmt.Sprintf("%s@%d", ck, now.UTC().Unix()/60)
				}
				bs.LowNotifiedKey = ""
				bs.EmptyNotifiedKey = ""
				if cfg.NotifyReset && bs.ResetNotifiedKey != resetMarker {
					bs.ResetNotifiedKey = resetMarker
					if active {
						events = append(events, Event{
							Kind:        KindReset,
							ProfileID:   id,
							ProfileName: profile.Name,
							Group:       b.Group,
							Bucket:      b.Name,
							Percent:     roundPercent(frac),
						})
					}
				}
			}

			// Detect depleted (0%) and low quota (<= threshold).
			if frac <= 0.0001 {
				if bs.EmptyNotifiedKey != ck {
					bs.EmptyNotifiedKey = ck
					bs.LowNotifiedKey = ck
					if active {
						ev := Event{
							Kind:        KindEmpty,
							ProfileID:   id,
							ProfileName: profile.Name,
							Group:       b.Group,
							Bucket:      b.Name,
							Percent:     0,
						}
						attachSuggestion(&ev, profiles, id, b.Group, b.Name, threshold)
						events = append(events, ev)
					}
				}
			} else if frac <= threshold+1e-9 {
				if bs.LowNotifiedKey != ck {
					bs.LowNotifiedKey = ck
					if active {
						ev := Event{
							Kind:        KindLow,
							ProfileID:   id,
							ProfileName: profile.Name,
							Group:       b.Group,
							Bucket:      b.Name,
							Percent:     roundPercent(frac),
						}
						attachSuggestion(&ev, profiles, id, b.Group, b.Name, threshold)
						events = append(events, ev)
					}
				}
			} else if ck != bs.LastResetKey && bs.LastResetKey != "" {
				// Entered a new reset window above threshold; clear previous window markers.
				bs.LowNotifiedKey = ""
				bs.EmptyNotifiedKey = ""
			}

			bs.LastFraction = floatPtr(frac)
			bs.LastResetKey = ck
			ps.Buckets[key] = bs
		}

		state.Profiles[id] = ps
	}

	// Prune deleted profiles only when a full list of known profiles was supplied?
	// No: Evaluate may be called after refreshing a single profile in Dashboard,
	// so keep other profiles' persisted state intact.
	return events
}

// FormatToast turns one or more alert events into a concise, privacy-safe title and body.
// Multiple simultaneous events are batched into a single Toast to prevent notification spam.
func FormatToast(events []Event) (string, string) {
	if len(events) == 0 {
		return "", ""
	}
	if len(events) == 1 {
		ev := events[0]
		switch ev.Kind {
		case KindEmpty:
			body := fmt.Sprintf("%s · %s depleted (0%%).", ev.ProfileName, bucketDisplay(ev))
			if ev.HasSuggestion {
				body += fmt.Sprintf(" Switch to %s (%d%%).", ev.SuggestionName, ev.SuggestionPct)
			}
			return "GravityQuota · Quota depleted", body
		case KindLow:
			body := fmt.Sprintf("%s · %s at %d%% remaining.", ev.ProfileName, bucketDisplay(ev), ev.Percent)
			if ev.HasSuggestion {
				body += fmt.Sprintf(" Switch to %s (%d%%).", ev.SuggestionName, ev.SuggestionPct)
			}
			return "GravityQuota · Low quota", body
		case KindReset:
			return "GravityQuota · Quota reset", fmt.Sprintf("%s · %s reset to %d%%.", ev.ProfileName, bucketDisplay(ev), ev.Percent)
		case KindAuth:
			return "GravityQuota · Sign-in required", fmt.Sprintf("%s session expired. Open GravityQuota to sign in.", ev.ProfileName)
		}
	}

	// Sort by severity so the most urgent alerts appear first in the batched toast.
	sorted := slices.Clone(events)
	slices.SortStableFunc(sorted, func(a, b Event) int {
		return severityRank(a.Kind) - severityRank(b.Kind)
	})

	lines := make([]string, 0, min(len(sorted), 3)+1)
	for i, ev := range sorted {
		if i >= 3 {
			lines = append(lines, fmt.Sprintf("+%d more alert(s)", len(sorted)-3))
			break
		}
		lines = append(lines, formatCompactLine(ev))
	}
	return fmt.Sprintf("GravityQuota · %d quota alerts", len(sorted)), strings.Join(lines, "\n")
}

func formatCompactLine(ev Event) string {
	switch ev.Kind {
	case KindEmpty:
		line := fmt.Sprintf("%s · %s: 0%%", ev.ProfileName, bucketDisplay(ev))
		if ev.HasSuggestion {
			line += fmt.Sprintf(" (try %s %d%%)", ev.SuggestionName, ev.SuggestionPct)
		}
		return line
	case KindLow:
		line := fmt.Sprintf("%s · %s: %d%%", ev.ProfileName, bucketDisplay(ev), ev.Percent)
		if ev.HasSuggestion {
			line += fmt.Sprintf(" (try %s %d%%)", ev.SuggestionName, ev.SuggestionPct)
		}
		return line
	case KindReset:
		return fmt.Sprintf("%s · %s: reset (%d%%)", ev.ProfileName, bucketDisplay(ev), ev.Percent)
	case KindAuth:
		return fmt.Sprintf("%s: sign-in required", ev.ProfileName)
	default:
		return ev.ProfileName
	}
}

func severityRank(kind Kind) int {
	switch kind {
	case KindEmpty:
		return 0
	case KindAuth:
		return 1
	case KindLow:
		return 2
	case KindReset:
		return 3
	default:
		return 4
	}
}

func attachSuggestion(ev *Event, profiles []Profile, excludeID, group, bucket string, threshold float64) {
	bestName := ""
	bestFrac := threshold
	for _, p := range profiles {
		pid := p.ID
		if pid == "" {
			pid = p.Name
		}
		if pid == excludeID || p.NeedsLogin || !p.HasData {
			continue
		}
		// Prefer exact (group, bucket) match; fall back to same group if bucket name differs.
		var exact, groupBest float64
		hasExact, hasGroup := false, false
		for _, b := range p.Buckets {
			if b.Disabled || !validFraction(b.Fraction) {
				continue
			}
			f := *b.Fraction
			if strings.EqualFold(b.Group, group) && strings.EqualFold(b.Name, bucket) {
				if !hasExact || f > exact {
					exact, hasExact = f, true
				}
			} else if strings.EqualFold(b.Group, group) {
				if !hasGroup || f > groupBest {
					groupBest, hasGroup = f, true
				}
			}
		}
		candidate := 0.0
		if hasExact {
			candidate = exact
		} else if hasGroup {
			candidate = groupBest
		} else {
			continue
		}
		if candidate > bestFrac+0.005 || (math.Abs(candidate-bestFrac) <= 0.005 && bestName != "" && p.Name < bestName && candidate > threshold+0.005) {
			bestFrac = candidate
			bestName = p.Name
		}
	}
	if bestName != "" {
		ev.HasSuggestion = true
		ev.SuggestionName = bestName
		ev.SuggestionPct = roundPercent(bestFrac)
	}
}

func bucketDisplay(ev Event) string {
	g := strings.TrimSpace(ev.Group)
	b := strings.TrimSpace(ev.Bucket)
	if g == "" {
		return b
	}
	if b == "" || strings.EqualFold(g, b) {
		return g
	}
	return g + " (" + b + ")"
}

func bucketKey(group, bucket string) string {
	return strings.ToLower(strings.TrimSpace(group)) + "\x00" + strings.ToLower(strings.TrimSpace(bucket))
}

func cycleKey(resetAt *time.Time) string {
	if resetAt != nil && !resetAt.IsZero() {
		return resetAt.UTC().Truncate(time.Minute).Format(time.RFC3339)
	}
	return "window"
}

func validFraction(f *float64) bool {
	return f != nil && !math.IsNaN(*f) && !math.IsInf(*f, 0) && *f >= 0 && *f <= 1
}

func floatPtr(v float64) *float64 { return &v }

func roundPercent(f float64) int {
	p := int(math.Round(f * 100))
	if p < 0 {
		return 0
	}
	if p > 100 {
		return 100
	}
	return p
}
