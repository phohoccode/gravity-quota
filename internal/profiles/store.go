package profiles

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"gravityquota/internal/agy"
	"gravityquota/internal/alerts"
	"gravityquota/internal/history"
)

var profileName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)
var driveName = regexp.MustCompile(`^[A-Za-z]:$`)

const DefaultRefreshInterval = 5 * time.Minute

type Store struct {
	Root string
	New  bool
}

type Profile struct {
	Name string
	Path string
}

type State struct {
	HistoryGeneration string        `json:"history_generation,omitempty"`
	ID                string        `json:"id,omitempty"`
	Binding           string        `json:"binding,omitempty"`
	SessionStamp      string        `json:"session_stamp,omitempty"`
	Snapshot          *agy.Snapshot `json:"snapshot,omitempty"`
	Failures          int           `json:"failures,omitempty"`
	RetryAfter        time.Time     `json:"retry_after,omitempty"`
	LastError         string        `json:"last_error,omitempty"`
	NeedsLogin        bool          `json:"needs_login,omitempty"`
	ImportedFrom      string        `json:"imported_from,omitempty"`
	MigrationID       string        `json:"migration_id,omitempty"`
}

func Open(root string) (Store, error) {
	return openStore(root, true)
}

func OpenExisting(root string) (Store, error) {
	return openStore(root, false)
}

func openStore(root string, create bool) (Store, error) {
	if root == "" {
		root = defaultRoot()
	}
	if !filepath.IsAbs(root) || filepath.VolumeName(root) == "" {
		return Store{}, errors.New("a local absolute Windows data directory is required")
	}
	root = filepath.Clean(root)
	if !driveName.MatchString(filepath.VolumeName(root)) {
		return Store{}, errors.New("profile storage must be on a local drive")
	}
	if err := checkLocalDrive(root); err != nil {
		return Store{}, err
	}
	parent := filepath.Dir(root)
	resolved, err := filepath.EvalSymlinks(parent)
	if err != nil || !strings.EqualFold(parent, resolved) {
		return Store{}, errors.New("the data directory needs an existing local parent without junctions or symbolic links")
	}
	created := false
	err = checkACL(root, true, true)
	if create && errors.Is(err, os.ErrNotExist) {
		if err := createPrivateDir(root); err != nil && !errors.Is(err, os.ErrExist) {
			return Store{}, fmt.Errorf("create private data directory: %w", err)
		}
		err = checkACL(root, true, true)
		created = err == nil
	}
	if err != nil {
		return Store{}, fmt.Errorf("data directory must have a protected ACL: %w", err)
	}
	return Store{Root: root, New: created}, nil
}

func (s Store) profile(name string) (Profile, error) {
	if !profileName.MatchString(name) {
		return Profile{}, errors.New("profile names use 1–32 lowercase letters, digits or hyphens, starting with a letter or digit")
	}
	return Profile{Name: name, Path: filepath.Join(s.Root, "p-"+name)}, nil
}

func (s Store) List(ctx context.Context) ([]string, error) {
	release, err := s.lockMigration(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	pending, err := s.pendingMigration()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(s.Root)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		name, ok := strings.CutPrefix(entry.Name(), "p-")
		if ok && profileName.MatchString(name) && !pending.contains(name) {
			names = append(names, name)
		}
	}
	return names, nil
}

type DashboardSettings struct {
	History     history.Config
	Alerts      alerts.Config
	TrayFocus   string
	Mode        string
	SkipInitial bool
	Interval    time.Duration
	ASCII       bool
	Monochrome  bool
}

type dashboardSettingsFile struct {
	History         *history.Config `json:"quota_history,omitempty"`
	Alerts          *alerts.Config  `json:"alerts,omitempty"`
	TrayFocus       string          `json:"tray_focus,omitempty"`
	Mode            string          `json:"refresh_mode,omitempty"`
	SkipInitial     bool            `json:"skip_initial_refresh,omitempty"`
	RefreshInterval string          `json:"refresh_interval"`
	ASCII           bool            `json:"ascii,omitempty"`
	Monochrome      bool            `json:"monochrome,omitempty"`
}

func (s Store) LoadDashboardSettings(ctx context.Context) (DashboardSettings, error) {
	defaults := DashboardSettings{Interval: DefaultRefreshInterval, Mode: "adaptive", History: history.DefaultConfig(s.New), Alerts: alerts.DefaultConfig()}
	unlock, err := s.lockMigration(ctx)
	if err != nil {
		return defaults, err
	}
	defer unlock()
	path := filepath.Join(s.Root, "dashboard.json")
	var settings dashboardSettingsFile
	err = readPrivateJSON(path, &settings)
	if errors.Is(err, os.ErrNotExist) {
		settings.History = &defaults.History
		settings.Alerts = &defaults.Alerts
		settings.Mode = "adaptive"
		settings.RefreshInterval = DefaultRefreshInterval.String()
		return defaults, writePrivateJSON(path, settings)
	}
	if err != nil {
		return defaults, err
	}
	interval, err := time.ParseDuration(settings.RefreshInterval)
	if err != nil || interval < 5*time.Second {
		return defaults, errors.New("dashboard refresh interval is invalid")
	}
	if settings.Mode == "" {
		settings.Mode = "fixed"
	}
	if !validRefreshMode(settings.Mode) {
		return defaults, errors.New("dashboard refresh mode is invalid")
	}
	config := history.DefaultConfig(false)
	if settings.History != nil {
		config = *settings.History
	}
	if err := config.Validate(); err != nil {
		return defaults, err
	}
	alertCfg := alerts.DefaultConfig()
	if settings.Alerts != nil {
		alertCfg = *settings.Alerts
		if alertCfg.LowThreshold == 0 {
			alertCfg.LowThreshold = alerts.DefaultConfig().LowThreshold
		}
	}
	if err := alertCfg.Validate(); err != nil {
		return defaults, err
	}
	return DashboardSettings{History: config, Alerts: alertCfg, TrayFocus: settings.TrayFocus, Mode: settings.Mode, SkipInitial: settings.SkipInitial, Interval: interval, ASCII: settings.ASCII, Monochrome: settings.Monochrome}, nil
}

func validRefreshMode(mode string) bool {
	return mode == "" || mode == "adaptive" || mode == "fixed" || mode == "manual"
}

func (s Store) SaveDashboardSettings(ctx context.Context, settings DashboardSettings) error {
	if settings.History.DefaultRange == 0 {
		settings.History = history.DefaultConfig(settings.History.Enabled)
	}
	if err := settings.History.Validate(); err != nil {
		return err
	}
	if settings.Alerts.LowThreshold == 0 {
		defaults := alerts.DefaultConfig()
		if !settings.Alerts.Enabled && !settings.Alerts.NotifyReset && !settings.Alerts.NotifyAuth && settings.Alerts.MutedUntil.IsZero() {
			settings.Alerts = defaults
		} else {
			settings.Alerts.LowThreshold = defaults.LowThreshold
		}
	}
	if err := settings.Alerts.Validate(); err != nil {
		return err
	}
	if settings.Interval < 5*time.Second || !validRefreshMode(settings.Mode) {
		return errors.New("dashboard refresh interval is invalid")
	}
	unlock, err := s.lockMigration(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	return writePrivateJSON(filepath.Join(s.Root, "dashboard.json"), dashboardSettingsFile{
		History:   &settings.History,
		Alerts:    &settings.Alerts,
		TrayFocus: settings.TrayFocus,
		Mode:      settings.Mode, SkipInitial: settings.SkipInitial,
		RefreshInterval: settings.Interval.String(), ASCII: settings.ASCII, Monochrome: settings.Monochrome,
	})
}

func (s Store) locked(ctx context.Context, name string) (Profile, func(), error) {
	profile, err := s.profile(name)
	if err != nil {
		return Profile{}, nil, err
	}
	if err := checkACL(s.Root, true, true); err != nil {
		return Profile{}, nil, err
	}
	release, err := lockFile(ctx, filepath.Join(s.Root, "lock-"+name))
	return profile, release, err
}

func (s Store) With(ctx context.Context, name string, use func(Profile) error) error {
	profile, release, err := s.locked(ctx, name)
	if err != nil {
		return err
	}
	defer release()
	if err := s.checkPending(name); err != nil {
		return err
	}
	if err := profile.Check(); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("profile %s does not exist", name)
		}
		return err
	}
	return use(profile)
}

func (s Store) Add(ctx context.Context, name string) error {
	profile, release, err := s.locked(ctx, name)
	if err != nil {
		return err
	}
	defer release()
	if err := s.checkPending(name); err != nil {
		return err
	}
	if err := createPrivateDir(profile.Path); err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("profile %s already exists", name)
		}
		return err
	}
	return profile.Check()
}

// Rename moves the whole profile so its private session and cache keep their identity.
func (s Store) Rename(ctx context.Context, oldName, newName string) error {
	oldProfile, err := s.profile(oldName)
	if err != nil {
		return err
	}
	newProfile, err := s.profile(newName)
	if err != nil {
		return err
	}
	if oldName == newName {
		return s.With(ctx, oldName, func(Profile) error { return nil })
	}
	unlockMigration, err := s.lockMigration(ctx)
	if err != nil {
		return err
	}
	defer unlockMigration()
	names := []string{oldName, newName}
	slices.Sort(names)
	for _, name := range names {
		_, unlock, err := s.locked(ctx, name)
		if err != nil {
			return err
		}
		defer unlock()
		if err := s.checkPending(name); err != nil {
			return err
		}
	}
	if err := oldProfile.Check(); err != nil {
		return err
	}
	if _, err := os.Lstat(newProfile.Path); err == nil {
		return fmt.Errorf("profile %s already exists", newName)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return movePrivatePath(oldProfile.Path, newProfile.Path, false)
}

func (s Store) Remove(ctx context.Context, name string) error {
	return s.removeID(ctx, name, "")
}
func (s Store) removeID(ctx context.Context, name, expectedID string) error {
	return s.With(ctx, name, func(p Profile) error {
		if expectedID != "" {
			state, err := p.Load()
			if err != nil {
				return err
			}
			if state.ID != expectedID {
				return errors.New("profile was replaced before removal; replacement retained")
			}
		}
		resolved, err := filepath.EvalSymlinks(p.Path)
		if err != nil {
			return err
		}
		if !strings.EqualFold(resolved, p.Path) || !strings.EqualFold(filepath.Dir(resolved), s.Root) {
			return errors.New("refusing to remove a profile outside the private data directory")
		}
		for _, operation := range []string{"login", "migrate"} {
			stage := Profile{Path: p.stagePath(operation)}
			if err := stage.Check(); !errors.Is(err, os.ErrNotExist) {
				if err != nil {
					return err
				}
				if err := stage.cleanup(); err != nil {
					return err
				}
			}
		}
		// Detach first so a partial deletion cannot leave an active profile.
		tombstone, err := os.MkdirTemp(s.Root, ".removed-")
		if err != nil {
			return err
		}
		if err := os.Rename(resolved, filepath.Join(tombstone, "profile")); err != nil {
			_ = os.Remove(tombstone)
			return err
		}
		if err := os.RemoveAll(tombstone); err != nil {
			return fmt.Errorf("profile detached but local cleanup needs attention: %w", err)
		}
		return nil
	})
}

func (p Profile) Check() error { return checkACL(p.Path, true, true) }

func (p Profile) configDir() string { return filepath.Join(p.Path, ".gemini", "antigravity-cli") }

func (p Profile) sessionPath() string { return filepath.Join(p.configDir(), "antigravity-oauth-token") }

func (p Profile) CheckSession() (string, error) {
	for _, path := range []string{filepath.Dir(p.configDir()), p.configDir()} {
		if err := checkACL(path, true, false); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return "", nil
			}
			return "", err
		}
	}
	path := p.sessionPath()
	err := checkACL(path, false, false)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return sessionStamp(path)
}

func (p Profile) Load() (State, error) {
	var state State
	if err := readPrivateJSON(filepath.Join(p.Path, "gq-state.json"), &state); err != nil && !errors.Is(err, os.ErrNotExist) {
		return State{}, err
	}
	if state.Snapshot != nil && state.Binding == "" {
		return State{}, errors.New("unbound cached quota")
	}
	changed := false
	if state.ID == "" {
		state.ID = rand.Text()
		changed = true
	}
	if state.HistoryGeneration == "" {
		state.HistoryGeneration = rand.Text()
		changed = true
	}
	if changed {
		if err := p.Save(state); err != nil {
			return State{}, err
		}
	}
	return state, nil
}

func readPrivateJSON(path string, target any) error {
	if err := checkACL(path, false, false); err != nil {
		return err
	}
	f, err := openPrivateRead(path)
	if err != nil {
		return err
	}
	defer f.Close()
	const max = 1 << 20
	body, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil || len(body) > max || json.Unmarshal(body, target) != nil {
		return errors.New("invalid local GravityQuota state")
	}
	return nil
}

func (p Profile) Save(state State) error {
	return writePrivateJSON(filepath.Join(p.Path, "gq-state.json"), state)
}

func writePrivateJSON(path string, value any) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".gq-state-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	writeErr := json.NewEncoder(f).Encode(value)
	if writeErr == nil {
		writeErr = f.Sync()
	}
	closeErr := f.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return err
	}
	if err := checkACL(f.Name(), false, false); err != nil {
		return err
	}
	return movePrivatePath(f.Name(), path, true)
}
