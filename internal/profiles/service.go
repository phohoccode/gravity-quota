package profiles

import (
	"context"
	cryptorand "crypto/rand"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sync"
	"time"

	"gravityquota/internal/agy"
	"gravityquota/internal/history"
)

var ErrAccountChanged = errors.New("account differs from the identity bound to this profile; sign in with the original account")

const (
	Live        = "live"
	Cached      = "cached"
	Stale       = "stale"
	Unavailable = "unavailable"
)

type quotaClient interface {
	Login(context.Context, string) (string, error)
	Usage(context.Context, string) (agy.Snapshot, string, error)
}

type Service struct {
	History *history.Manager
	Store
	Client  quotaClient
	Timeout time.Duration
	TTL     time.Duration
	Workers int
	Now     func() time.Time
}

func (s Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

type Result struct {
	ID         string        `json:"-"`
	Failures   int           `json:"-"`
	Name       string        `json:"profile"`
	Status     string        `json:"status"`
	Snapshot   *agy.Snapshot `json:"quota,omitempty"`
	Error      string        `json:"error,omitempty"`
	RetryAfter *time.Time    `json:"retry_after,omitempty"`
	NeedsLogin bool          `json:"needs_login,omitempty"`
}

func (s Service) Login(ctx context.Context, name string) error {
	_, err := s.SignIn(ctx, name, nil)
	return err
}

type SignInPhase uint8

const (
	VerifyingIdentity SignInPhase = iota
	RefreshingQuota
)

// SignIn verifies an isolated new session before publishing it. A query failure
// after identity verification is reported on the result for the signed-in account.
func (s Service) SignIn(ctx context.Context, name string, progress func(SignInPhase)) (Result, error) {
	report := func(phase SignInPhase) {
		if progress != nil {
			progress(phase)
		}
	}
	var result Result
	err := s.With(ctx, name, func(p Profile) (err error) {
		state, err := p.Load()
		if err != nil {
			return err
		}
		stamp, err := p.CheckSession()
		if err != nil {
			return err
		}
		stage, err := p.stage("login")
		if err != nil {
			return err
		}
		backup := filepath.Join(stage.Path, "previous-session")
		defer func() {
			if _, backupErr := os.Lstat(backup); errors.Is(backupErr, os.ErrNotExist) || err == nil {
				_ = stage.cleanup()
			}
		}()
		identity, err := s.Client.Login(ctx, stage.Path)
		if err != nil {
			return err
		}
		report(VerifyingIdentity)
		if identity != "" && state.Binding != "" && state.Binding != identity {
			return ErrAccountChanged
		}
		if identity != "" {
			report(RefreshingQuota)
		}
		query, cancel := context.WithTimeout(ctx, s.Timeout)
		snapshot, usageIdentity, quotaErr := s.Client.Usage(query, stage.Path)
		cancel()
		if err := ctx.Err(); err != nil {
			return err
		}
		if usageIdentity != "" {
			if (identity != "" && identity != usageIdentity) || (state.Binding != "" && state.Binding != usageIdentity) {
				return ErrAccountChanged
			}
			if identity == "" {
				identity = usageIdentity
				report(RefreshingQuota)
			}
		}
		if errors.Is(quotaErr, agy.ErrAuthentication) {
			return quotaErr
		}
		if identity == "" || errors.Is(quotaErr, agy.ErrIsolation) {
			return agy.ErrIsolation
		}
		newStamp, err := stage.CheckSession()
		if err != nil {
			return err
		}
		if newStamp == "" {
			return agy.ErrIsolation
		}
		if current, err := p.CheckSession(); err != nil || current != stamp {
			return errors.Join(errors.New("session changed during sign-in; retry"), err)
		}
		result = Result{Name: name, Status: Live, Snapshot: &snapshot}
		if quotaErr != nil {
			result = Result{Name: name, Status: Unavailable, Error: quotaErr.Error()}
			if state.Binding == identity && state.SessionStamp == stamp && stamp != "" && !state.NeedsLogin && state.Snapshot != nil {
				result.Status, result.Snapshot = Stale, state.Snapshot
			}
		}
		state = State{
			HistoryGeneration: cryptorand.Text(),
			ID:                state.ID,
			Binding:           identity, SessionStamp: newStamp, Snapshot: result.Snapshot, LastError: result.Error,
			ImportedFrom: state.ImportedFrom, MigrationID: state.MigrationID,
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		result.ID = state.ID
		if err := commitSignIn(p, stage, stamp, backup, state); err != nil {
			return err
		}
		if result.Status == Live && result.Snapshot != nil && s.History != nil {
			s.History.Record(state.ID, p.Name, state.HistoryGeneration, *result.Snapshot)
		}
		return nil
	})
	return result, err
}

func commitSignIn(profile, stage Profile, previousStamp, backup string, state State) (err error) {
	if err := profile.ensureSessionDir(); err != nil {
		return err
	}
	if err := stage.Save(state); err != nil {
		return err
	}
	if previousStamp != "" {
		if err := movePrivatePath(profile.sessionPath(), backup, false); err != nil {
			return err
		}
		defer func() {
			if err != nil {
				err = errors.Join(err, movePrivatePath(backup, profile.sessionPath(), true))
			}
		}()
	}
	if err := movePrivatePath(stage.sessionPath(), profile.sessionPath(), false); err != nil {
		return err
	}
	err = movePrivatePath(filepath.Join(stage.Path, "gq-state.json"), filepath.Join(profile.Path, "gq-state.json"), true)
	if err != nil && previousStamp == "" {
		err = errors.Join(err, os.Remove(profile.sessionPath()))
	}
	return err
}

func (s Service) fetch(ctx context.Context, p Profile, state *State) (Result, error) {
	snapshot, identity, err := s.Client.Usage(ctx, p.Path)
	if identity != "" && state.Binding != "" && state.Binding != identity {
		return Result{}, ErrAccountChanged
	}
	if err != nil {
		return Result{}, err
	}
	if state.Binding == "" {
		return Result{}, agy.ErrAuthentication
	}
	if identity == "" {
		return Result{}, agy.ErrIsolation
	}
	stamp, err := p.CheckSession()
	if err != nil {
		return Result{}, err
	}
	if stamp == "" {
		return Result{}, agy.ErrIsolation
	}
	generation := state.HistoryGeneration
	// Usage has verified the bound identity. Token metadata changes keep the
	// generation; explicit sign-in creates a new one in the staged commit.
	if generation == "" {
		generation = cryptorand.Text()
	}
	*state = State{
		HistoryGeneration: generation,
		ID:                state.ID,
		Binding:           identity, SessionStamp: stamp, Snapshot: &snapshot,
		ImportedFrom: state.ImportedFrom, MigrationID: state.MigrationID,
	}
	if err := p.Save(*state); err != nil {
		return Result{}, err
	}
	return Result{Name: p.Name, Status: Live, Snapshot: &snapshot}, nil
}

func (s Service) lookup(parent context.Context, name string, force bool) Result {
	return s.lookupSince(parent, name, force, s.now())
}

func (s Service) lookupSince(parent context.Context, name string, force bool, requestedAt time.Time) Result {
	return s.lookupExpected(parent, name, "", force, requestedAt)
}

// QueryProfile binds queued work to a stable profile identity, including across renames.
func (s Service) QueryProfile(ctx context.Context, name, id string, force bool) Result {
	return s.lookupExpected(ctx, name, id, force, s.now())
}

func (s Service) lookupExpected(parent context.Context, name, expectedID string, force bool, requestedAt time.Time) Result {
	ctx, cancel := context.WithTimeout(parent, s.Timeout)
	defer cancel()
	result := Result{Name: name, Status: Unavailable}
	err := s.With(ctx, name, func(p Profile) error {
		state, err := p.Load()
		if err != nil {
			return err
		}
		defer func() { result.ID = state.ID; result.Failures = state.Failures }()
		if expectedID != "" && state.ID != expectedID {
			return errors.New("profile was replaced")
		}
		stamp, err := p.CheckSession()
		if err != nil {
			return err
		}
		if stamp == "" || state.Binding == "" {
			result.NeedsLogin = true
			return agy.ErrAuthentication
		}
		if state.NeedsLogin && stamp == state.SessionStamp {
			result.NeedsLogin = true
			if state.LastError == ErrAccountChanged.Error() {
				return ErrAccountChanged
			}
			return agy.ErrAuthentication
		}
		now := s.now()
		trusted := stamp == state.SessionStamp && state.Snapshot != nil
		if trusted && !force && !now.Before(state.Snapshot.FetchedAt) && now.Sub(state.Snapshot.FetchedAt) < s.TTL && state.LastError == "" {
			result = Result{Name: name, Status: Cached, Snapshot: state.Snapshot}
			return nil
		}
		// A forced request queued behind another refresh should reuse the
		// snapshot produced after that request began instead of hitting agy again.
		if trusted && force && !state.Snapshot.FetchedAt.Before(requestedAt) &&
			!now.Before(state.Snapshot.FetchedAt) && state.LastError == "" {
			result = Result{Name: name, Status: Cached, Snapshot: state.Snapshot}
			return nil
		}
		if now.Before(state.RetryAfter) && stamp == state.SessionStamp {
			result = retryResult(name, state, trusted)
			return nil
		}
		live, err := s.fetch(ctx, p, &state)
		if err == nil {
			result = live
			if live.Snapshot != nil && s.History != nil {
				s.History.Record(state.ID, p.Name, state.HistoryGeneration, *live.Snapshot)
			}
			return nil
		}
		if parent.Err() != nil {
			return err
		}
		stampAfter, stampErr := p.CheckSession()
		if errors.Is(err, agy.ErrAuthentication) || errors.Is(err, ErrAccountChanged) {
			result.NeedsLogin = true
			return errors.Join(err, stampErr, p.Save(State{
				HistoryGeneration: state.HistoryGeneration,
				ID:                state.ID,
				Binding:           state.Binding, SessionStamp: stampAfter, LastError: err.Error(), NeedsLogin: true, ImportedFrom: state.ImportedFrom,
			}))
		}
		trusted = trusted && stampErr == nil && stampAfter == stamp && !errors.Is(err, agy.ErrIsolation)
		if !trusted {
			state.Snapshot = nil
		}
		state.SessionStamp = stampAfter
		state.NeedsLogin = false
		state.Failures = min(max(0, state.Failures)+1, 8)
		delay := retryDelay(state.Failures)
		if bound := min(delay/10, 5*time.Minute-delay); bound > 0 {
			delay += time.Duration(rand.Int64N(int64(bound)))
		}
		state.RetryAfter = s.now().Add(delay)
		state.LastError = err.Error()
		if saveErr := p.Save(state); saveErr != nil {
			return errors.Join(err, saveErr)
		}
		result = retryResult(name, state, trusted)
		return nil
	})
	if err != nil {
		result.Error = err.Error()
	}
	return result
}

func retryDelay(failures int) time.Duration {
	return min(5*time.Second<<uint(max(0, min(failures-1, 7))), 5*time.Minute)
}

func retryResult(name string, state State, trusted bool) Result {
	r := Result{Name: name, Status: Unavailable, Error: state.LastError, RetryAfter: &state.RetryAfter}
	if trusted {
		r.Status, r.Snapshot = Stale, state.Snapshot
	}
	return r
}

func (s Service) Query(ctx context.Context, names []string, force bool) ([]Result, error) {
	if len(names) == 0 {
		var err error
		names, err = s.Store.List(ctx)
		if err != nil {
			return nil, err
		}
	}
	if len(names) == 0 {
		return []Result{}, nil
	}
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		if _, err := s.Store.profile(name); err != nil {
			return nil, err
		}
		if seen[name] {
			return nil, fmt.Errorf("profile %s was supplied more than once", name)
		}
		seen[name] = true
	}
	results := make([]Result, len(names))
	jobs := make(chan int, len(names))
	for i := range names {
		jobs <- i
	}
	close(jobs)
	var wg sync.WaitGroup
	for range min(max(1, s.Workers), len(names)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if ctx.Err() != nil {
					return
				}
				results[i] = s.lookup(ctx, names[i], force)
			}
		}()
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return results, nil
}
