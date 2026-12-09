package profiles

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"gravityquota/internal/agy"
)

var errAccountChanged = errors.New("account differs from the identity bound to this profile; sign in with the original account")

const (
	Live        = "live"
	Cached      = "cached"
	Stale       = "stale"
	Unavailable = "unavailable"
)

type quotaClient interface {
	Login(context.Context, string) error
	Usage(context.Context, string) (agy.Snapshot, string, error)
}

type Service struct {
	Store
	Client  quotaClient
	Timeout time.Duration
	TTL     time.Duration
	Workers int
}

type Result struct {
	Name       string        `json:"profile"`
	Status     string        `json:"status"`
	Snapshot   *agy.Snapshot `json:"quota,omitempty"`
	Error      string        `json:"error,omitempty"`
	RetryAfter *time.Time    `json:"retry_after,omitempty"`
	NeedsLogin bool          `json:"needs_login,omitempty"`
}

func (s Service) Login(ctx context.Context, name string) error {
	return s.With(ctx, name, func(p Profile) (err error) {
		state, err := p.Load()
		if err != nil {
			return err
		}
		stamp, err := p.CheckSession()
		if err != nil {
			return err
		}
		if stamp == "" && state.Binding == "" {
			return s.signIn(ctx, p, &state)
		}
		// agy manages the new session in a separate home until the account is verified.
		stage, err := p.stage("login")
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, stage.cleanup()) }()
		if err := s.signIn(ctx, stage, &state); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if current, err := p.CheckSession(); err != nil || current != stamp {
			return errors.Join(errors.New("session changed during sign-in; retry"), err)
		}
		if err := p.ensureSessionDir(); err != nil {
			return err
		}
		if err := movePrivatePath(stage.sessionPath(), p.sessionPath(), true); err != nil {
			return err
		}
		state.SessionStamp, err = p.CheckSession()
		if err != nil {
			return err
		}
		return p.Save(state)
	})
}

func (s Service) signIn(ctx context.Context, p Profile, state *State) error {
	if err := s.Client.Login(ctx, p.Path); err != nil {
		return err
	}
	query, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	_, err := s.fetch(query, p, state, true)
	return err
}

func (s Service) fetch(ctx context.Context, p Profile, state *State, bind bool) (Result, error) {
	snapshot, identity, err := s.Client.Usage(ctx, p.Path)
	if identity != "" && state.Binding != "" && state.Binding != identity {
		return Result{}, errAccountChanged
	}
	if err != nil {
		return Result{}, err
	}
	if !bind && state.Binding == "" {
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
	*state = State{
		Binding: identity, SessionStamp: stamp, Snapshot: &snapshot,
		ImportedFrom: state.ImportedFrom, MigrationID: state.MigrationID,
	}
	if err := p.Save(*state); err != nil {
		return Result{}, err
	}
	return Result{Name: p.Name, Status: Live, Snapshot: &snapshot}, nil
}

func (s Service) lookup(parent context.Context, name string, force bool) Result {
	ctx, cancel := context.WithTimeout(parent, s.Timeout)
	defer cancel()
	result := Result{Name: name, Status: Unavailable}
	err := s.With(ctx, name, func(p Profile) error {
		state, err := p.Load()
		if err != nil {
			return err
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
			if state.LastError == errAccountChanged.Error() {
				return errAccountChanged
			}
			return agy.ErrAuthentication
		}
		now := time.Now().UTC()
		trusted := stamp == state.SessionStamp && state.Snapshot != nil
		if trusted && !force && !now.Before(state.Snapshot.FetchedAt) && now.Sub(state.Snapshot.FetchedAt) < s.TTL && state.LastError == "" {
			result = Result{Name: name, Status: Cached, Snapshot: state.Snapshot}
			return nil
		}
		if now.Before(state.RetryAfter) && stamp == state.SessionStamp {
			result = retryResult(name, state, trusted)
			return nil
		}
		live, err := s.fetch(ctx, p, &state, false)
		if err == nil {
			result = live
			return nil
		}
		if parent.Err() != nil {
			return err
		}
		stampAfter, stampErr := p.CheckSession()
		if errors.Is(err, agy.ErrAuthentication) || errors.Is(err, errAccountChanged) {
			result.NeedsLogin = true
			return errors.Join(err, stampErr, p.Save(State{
				Binding: state.Binding, SessionStamp: stampAfter, LastError: err.Error(), NeedsLogin: true, ImportedFrom: state.ImportedFrom,
			}))
		}
		trusted = trusted && stampErr == nil && stampAfter == stamp && !errors.Is(err, agy.ErrIsolation)
		if !trusted {
			state.Snapshot = nil
		}
		state.SessionStamp = stampAfter
		state.NeedsLogin = false
		state.Failures = min(max(0, state.Failures)+1, 8)
		state.RetryAfter = time.Now().UTC().Add(retryDelay(state.Failures))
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
