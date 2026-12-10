// Package history stores validated quota observations locally. It never invokes a provider.
package history

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
	"unicode"

	"gravityquota/internal/agy"
)

const SchemaVersion = 1
const MaxSamples = 4096
const MaxQueryRows = 500000

var ErrDisabled = errors.New("history collection is disabled")
var ErrObsolete = errors.New("observation belongs to an obsolete profile/session")
var ErrCleared = errors.New("history was cleared by another session; pending observations discarded")
var ErrInvalidRecord = errors.New("invalid historical record; database preserved")
var ErrTruncated = errors.New("history query reached its safety limit; select a smaller time range")
var identifier = regexp.MustCompile(`^[A-Za-z0-9_-]{1,96}$`)
var email = regexp.MustCompile(`[^\s@]+@[^\s@]+\.[^\s@]+`)

type Config struct {
	Enabled       bool          `json:"enabled"`
	RetentionDays int           `json:"retention_days"` // Zero means explicitly selected unlimited.
	DefaultRange  time.Duration `json:"default_range"`
	Forecast      bool          `json:"forecast"`
}

func DefaultConfig(enabled bool) Config { return Config{enabled, 30, 24 * time.Hour, true} }
func (c Config) Validate() error {
	switch c.RetentionDays {
	case 0, 7, 30, 90, 180, 365:
	default:
		return errors.New("retention must be 7, 30, 90, 180, 365 days or explicit unlimited (0)")
	}
	if c.DefaultRange < time.Hour || c.DefaultRange > 90*24*time.Hour {
		return errors.New("history range must be between 1 hour and 90 days")
	}
	return nil
}

type Observation struct {
	ID              string    `json:"observation_id"`
	ProfileID       string    `json:"profile_id"`
	ProfileName     string    `json:"profile_name"`
	Generation      string    `json:"identity_generation"`
	At              time.Time `json:"observed_at_utc"`
	ProviderVersion string    `json:"provider_version,omitempty"`
	Source          string    `json:"source"`
	Validated       bool      `json:"validated"`
	Samples         []Sample  `json:"samples"`
}
type Sample struct {
	GroupID   string     `json:"group_id"`
	BucketID  string     `json:"bucket_id"`
	Group     string     `json:"quota_group"`
	Bucket    string     `json:"quota_bucket"`
	Window    string     `json:"quota_window,omitempty"`
	Fraction  *float64   `json:"remaining_fraction"`
	Count     *int64     `json:"remaining_count,omitempty"`
	Reset     *time.Time `json:"reset_at_utc,omitempty"`
	Disabled  bool       `json:"disabled,omitempty"`
	Exhausted bool       `json:"exhausted,omitempty"`
}
type Point struct {
	ObservationID   string    `json:"observation_id"`
	ProfileID       string    `json:"profile_id"`
	ProfileName     string    `json:"profile_name"`
	Generation      string    `json:"identity_generation"`
	At              time.Time `json:"observed_at_utc"`
	Source          string    `json:"observation_source"`
	ProviderVersion string    `json:"provider_version,omitempty"`
	Sample
}
type Filter struct {
	ProfileID   string
	GroupID     string
	BucketID    string
	From, Until time.Time
	Limit       int
}

func (f Filter) Validate() error {
	if len(f.GroupID) > 128 || len(f.BucketID) > 128 {
		return errors.New("quota identifiers exceed query safety bound")
	}
	if f.ProfileID != "" && !identifier.MatchString(f.ProfileID) {
		return errors.New("invalid profile ID")
	}
	if !validTime(f.From) || !validTime(f.Until) || !f.Until.After(f.From) {
		return errors.New("invalid UTC history range (supported years 2000–2100)")
	}
	if f.Limit < 0 || f.Limit > MaxQueryRows {
		return errors.New("query limit exceeds safety bound")
	}
	return nil
}

type Series struct {
	ProfileID   string `json:"profile_id"`
	ProfileName string `json:"profile_name"`
	GroupID     string `json:"group_id"`
	BucketID    string `json:"bucket_id"`
	Group       string `json:"quota_group"`
	Bucket      string `json:"quota_bucket"`
	Window      string `json:"quota_window"`
	Archived    bool   `json:"archived"`
}
type Statistics struct {
	DatabaseBytes int64               `json:"database_bytes"`
	WALBytes      int64               `json:"wal_bytes"`
	Observations  int64               `json:"observations"`
	Samples       int64               `json:"samples"`
	Oldest        *time.Time          `json:"oldest_observation,omitempty"`
	Newest        *time.Time          `json:"newest_observation,omitempty"`
	Profiles      []ProfileStatistics `json:"profiles"`
}
type ProfileStatistics struct {
	ID           string `json:"profile_id"`
	Name         string `json:"profile_name"`
	Archived     bool   `json:"archived"`
	Observations int64  `json:"observations"`
	Samples      int64  `json:"samples"`
}

func validTime(t time.Time) bool { return !t.IsZero() && t.Year() >= 2000 && t.Year() <= 2100 }
func label(s string) string {
	var b strings.Builder
	for _, r := range s {
		if !unicode.IsControl(r) && !unicode.Is(unicode.Cf, r) {
			b.WriteRune(r)
		}
		if b.Len() >= 160 {
			break
		}
	}
	return email.ReplaceAllString(strings.TrimSpace(b.String()), "[redacted]")
}
func key(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		fmt.Fprintf(h, "%d:%s", len(p), p)
	}
	return hex.EncodeToString(h.Sum(nil))
}
func cloneFloat(f *float64) *float64 {
	if f == nil {
		return nil
	}
	v := *f
	return &v
}
func cloneCount(c *int64) *int64 {
	if c == nil {
		return nil
	}
	v := *c
	return &v
}

// Normalize copies only quota fields. No binding, session stamp, token or raw log
// is accepted. Fallback keys include ordinals to avoid merging duplicate labels;
// reordered/renamed fallback series can split, which is safer than false continuity.
func Normalize(profileID, name, generation, providerVersion string, snapshot agy.Snapshot) (Observation, error) {
	o := Observation{ID: rand.Text(), ProfileID: profileID, ProfileName: label(name), Generation: generation, At: snapshot.FetchedAt.UTC(), ProviderVersion: label(providerVersion), Source: "live", Validated: true}
	groups := map[string]bool{}
	for gi, g := range snapshot.Groups {
		groupID := key("fallback-group", g.Name, fmt.Sprint(gi))
		if g.ID != "" {
			groupID = key("provider-group", g.ID)
		}
		if groups[groupID] {
			return Observation{}, errors.New("ambiguous duplicate quota group identifier")
		}
		groups[groupID] = true
		buckets := map[string]bool{}
		for bi, b := range g.Buckets {
			if len(o.Samples) >= MaxSamples {
				return Observation{}, errors.New("too many quota samples")
			}
			bucketID := key("fallback-bucket", b.Name, b.Window, fmt.Sprint(bi))
			if b.ID != "" {
				bucketID = key("provider-bucket", b.ID, b.Window)
			}
			if buckets[bucketID] {
				return Observation{}, errors.New("ambiguous duplicate quota bucket identifier")
			}
			buckets[bucketID] = true
			s := Sample{GroupID: groupID, BucketID: bucketID, Group: label(g.Name), Bucket: label(b.Name), Window: label(b.Window), Fraction: cloneFloat(b.Fraction), Count: cloneCount(b.Count), Disabled: b.Disabled, Exhausted: b.Exhausted}
			if b.Reset != nil {
				v := b.Reset.UTC()
				s.Reset = &v
			}
			o.Samples = append(o.Samples, s)
		}
	}
	return o, o.Validate(false)
}
func (o Observation) Validate(allowSynthetic bool) error {
	if !identifier.MatchString(o.ID) || !identifier.MatchString(o.ProfileID) || !identifier.MatchString(o.Generation) || !validTime(o.At) || !o.Validated {
		return errors.New("invalid observation identity, time or validation state")
	}
	if o.Source != "live" && !(allowSynthetic && o.Source == "synthetic") {
		return errors.New("only validated live observations are eligible")
	}
	if len(o.Samples) == 0 || len(o.Samples) > MaxSamples {
		return errors.New("missing or excessive quota samples")
	}
	if len(o.ProfileName) > 192 || o.ProfileName != label(o.ProfileName) || len(o.ProviderVersion) > 192 || o.ProviderVersion != label(o.ProviderVersion) {
		return errors.New("unsafe observation labels")
	}
	seen := map[string]bool{}
	for _, s := range o.Samples {
		if len(s.GroupID) != 64 || len(s.BucketID) != 64 {
			return errors.New("invalid series identifier")
		}
		if _, err := hex.DecodeString(s.GroupID + s.BucketID); err != nil {
			return err
		}
		id := s.GroupID + s.BucketID
		if seen[id] {
			return errors.New("duplicate series in observation")
		}
		seen[id] = true
		for _, v := range []string{s.Group, s.Bucket, s.Window} {
			if len(v) > 192 || v != label(v) {
				return errors.New("unsafe quota label")
			}
		}
		if s.Fraction != nil && (math.IsNaN(*s.Fraction) || math.IsInf(*s.Fraction, 0) || *s.Fraction < 0 || *s.Fraction > 1) {
			return errors.New("invalid quota fraction")
		}
		if s.Count != nil && *s.Count < 0 {
			return errors.New("negative quota count")
		}
		if s.Reset != nil && !validTime(*s.Reset) {
			return errors.New("invalid reset timestamp")
		}
	}
	return nil
}
