package agy

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unicode"
)

var (
	ErrAuthentication = errors.New("authentication required; run gq login for this profile")
	ErrIsolation      = errors.New("agy did not verify isolated file-based authentication")
	ErrSchema         = errors.New("agy returned an incompatible quota response")
	ErrRateLimited    = errors.New("agy quota request was rate limited")
	ErrNetwork        = errors.New("agy could not reach the quota service")
	identityPattern   = regexp.MustCompile(`server_oauth\.go:.*applyAuthResult: email=([^@\s",;]+@[^@\s",;]+)`)
	rateLimitCode     = regexp.MustCompile(`"(?:code|status_code)"\s*:\s*429\b`)
)

type Client struct{ path string }

type Snapshot struct {
	FetchedAt time.Time `json:"fetched_at"`
	Groups    []Group   `json:"groups"`
}

type Group struct {
	Name    string   `json:"name"`
	Buckets []Bucket `json:"buckets"`
}

type Bucket struct {
	Name      string     `json:"name"`
	Window    string     `json:"window,omitempty"`
	Fraction  *float64   `json:"remaining_fraction,omitempty"`
	Count     *int64     `json:"remaining_count,omitempty"`
	Reset     *time.Time `json:"reset_at,omitempty"`
	Disabled  bool       `json:"disabled,omitempty"`
	Exhausted bool       `json:"exhausted,omitempty"`
}

func Open(binary string) (Client, error) {
	if binary != "" && !filepath.IsAbs(binary) {
		return Client{}, errors.New("supply an absolute path with --agy")
	}
	for _, candidate := range candidates(binary) {
		if path, err := exec.LookPath(candidate); err == nil {
			return Client{path: path}, nil
		}
	}
	if binary != "" {
		return Client{}, fmt.Errorf("agy executable not found at %s", binary)
	}
	return Client{}, ErrNotInstalled
}

var ErrNotInstalled = errors.New("Antigravity CLI was not found; open gq to install it or supply its path with --agy")

func candidates(binary string) []string {
	if binary != "" {
		return []string{binary}
	}
	paths := []string{"agy"}
	if standard := officialPath(); standard != "" {
		paths = append(paths, standard)
	}
	return paths
}

func officialPath() string {
	if local := os.Getenv("LOCALAPPDATA"); runtime.GOOS == "windows" && filepath.IsAbs(local) {
		return filepath.Join(local, "agy", "bin", "agy.exe")
	}
	return ""
}

// Ready finds a compatible installation even when an older copy appears on PATH.
func Ready(ctx context.Context, binary string) (Client, string, error) {
	if binary != "" {
		client, err := Open(binary)
		if err != nil {
			return Client{}, "", err
		}
		version, err := client.Version(ctx)
		return client, version, err
	}
	var versionErr error
	for _, candidate := range candidates("") {
		path, err := exec.LookPath(candidate)
		if err != nil {
			continue
		}
		client := Client{path: path}
		version, err := client.Version(ctx)
		if err == nil {
			return client, version, nil
		}
		versionErr = err
	}
	if versionErr == nil {
		versionErr = ErrNotInstalled
	}
	return Client{}, "", versionErr
}

func (c Client) Version(ctx context.Context) (string, error) {
	out, err := run(ctx, c.path, "--version")
	if err != nil {
		return "", err
	}
	version := versionPattern.FindSubmatch(out)
	if version == nil {
		return "", errors.New("unrecognized agy version output")
	}
	var major, minor, patch int
	if _, err := fmt.Sscanf(string(version[1]), "%d.%d.%d", &major, &minor, &patch); err != nil ||
		major < 1 || major == 1 && (minor < 5 || minor == 5 && patch < 22) {
		return "", errors.New("agy v1.5.22 or later is required")
	}
	return string(version[1]), nil
}

func (c Client) Login(ctx context.Context, home string) error {
	if err := c.verifyStorage(ctx, home); err != nil {
		return err
	}
	_, trace, err := c.execute(ctx, home, login)
	if err != nil {
		return err
	}
	if !trace.fileMode || trace.conflict {
		return ErrIsolation
	}
	return nil
}

func (c Client) verifyStorage(ctx context.Context, home string) error {
	check, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_, _, err := c.execute(check, home, verifyStorage)
	return err
}

func (c Client) Usage(ctx context.Context, home string) (Snapshot, string, error) {
	path := filepath.Join(home, ".gemini", "antigravity-cli", "antigravity-oauth-token")
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return Snapshot{}, "", ErrAuthentication
	} else if err != nil {
		return Snapshot{}, "", ErrIsolation
	}
	out, trace, err := c.execute(ctx, home, usage)
	if errors.Is(err, ErrAuthentication) && (!trace.fileMode || trace.conflict) {
		return Snapshot{}, "", ErrIsolation
	}
	if err != nil {
		return Snapshot{}, trace.verifiedIdentity(), err
	}
	snapshot, err := parseQuota(out)
	if trace.verifiedIdentity() == "" {
		return Snapshot{}, "", ErrIsolation
	}
	return snapshot, trace.verifiedIdentity(), err
}

type traceResult struct {
	fileMode bool
	identity string
	conflict bool
	auth     bool
}

func (t traceResult) verifiedIdentity() string {
	if !t.fileMode || t.conflict {
		return ""
	}
	return t.identity
}

func readTrace(ctx context.Context, listener net.Listener, result chan<- traceResult, ready chan<- struct{}) {
	var trace traceResult
	defer func() { result <- trace }()
	conn, err := listener.Accept()
	if err != nil {
		return
	}
	closed := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		_ = conn.Close()
		close(closed)
	})
	defer func() {
		if stop() {
			_ = conn.Close()
		} else {
			<-closed
		}
	}()
	scan := bufio.NewScanner(conn)
	scan.Buffer(make([]byte, 8192), 256<<10)
	for scan.Scan() {
		line := scan.Bytes()
		if !trace.fileMode && bytes.Contains(line, []byte("composite_token_storage.go:")) &&
			bytes.Contains(line, []byte("Using file-based token storage")) {
			trace.fileMode = true
			close(ready)
		}
		if match := identityPattern.FindSubmatch(line); match != nil {
			hash := sha256.Sum256(bytes.ToLower(match[1]))
			id := fmt.Sprintf("%x", hash)
			trace.conflict = trace.conflict || trace.identity != "" && trace.identity != id
			trace.identity = id
		}
		if bytes.Contains(line, []byte("oauth.go:")) && requiresLogin(string(line)) {
			trace.auth = true
		}
	}
	trace.conflict = trace.conflict || scan.Err() != nil
}

type operation uint8

const (
	usage operation = iota
	login
	verifyStorage
)

func (c Client) execute(ctx context.Context, home string, op operation) ([]byte, traceResult, error) {
	pipe, listener, err := tracePipe()
	if err != nil {
		return nil, traceResult{}, errors.New("cannot create a private diagnostic pipe")
	}
	traceCtx, cancel := context.WithCancel(ctx)
	result := make(chan traceResult, 1)
	defer func() {
		_ = listener.Close()
		cancel()
		if result != nil {
			<-result
		}
	}()
	ready := make(chan struct{})
	go readTrace(traceCtx, listener, result, ready)

	commandCtx, stopCommand := context.WithCancel(ctx)
	defer stopCommand()
	if op == verifyStorage {
		// An empty profile may offer sign-in in print mode. Stop as soon as
		// agy confirms the storage backend, before the interactive launch.
		done := make(chan struct{})
		defer func() { stopCommand(); <-done }()
		go func() {
			defer close(done)
			select {
			case <-ready:
				stopCommand()
			case <-commandCtx.Done():
			}
		}()
	}
	args := []string{"--log-file", pipe}
	interactive := op == login
	if !interactive {
		args = append(args, "-p", "/usage", "--output-format", "json")
	}
	cmd := exec.CommandContext(commandCtx, c.path, args...)
	cmd.Dir = home
	cmd.Env = profileEnv(cmd.Environ(), home)
	if !interactive {
		cmd.Env = append(cmd.Env, "AGY_CLI_NONINTERACTIVE_HEADLESS=1")
	}
	cmd.WaitDelay = 2 * time.Second
	var out, stderr cappedBuffer
	if interactive {
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	} else {
		cmd.Stdout, cmd.Stderr = &out, &stderr
	}
	var runErr error
	if interactive {
		runErr = cmd.Run()
	} else {
		runErr = runCommand(cmd)
	}
	if op == verifyStorage {
		select {
		case <-ready:
			return nil, traceResult{fileMode: true}, nil
		case trace := <-result:
			result = nil
			if trace.fileMode {
				return nil, trace, nil
			}
		case <-ctx.Done():
		case <-time.After(time.Second):
		}
		return nil, traceResult{}, ErrIsolation
	}
	if ctx.Err() != nil {
		return nil, traceResult{}, ctx.Err()
	}
	if out.truncated {
		return nil, traceResult{}, ErrSchema
	}
	if interactive && runErr != nil {
		return nil, traceResult{}, errors.New("agy login exited unsuccessfully")
	}
	select {
	case trace := <-result:
		result = nil
		if !interactive && (runErr != nil || failedUsageEnvelope(out.Bytes())) {
			return nil, trace, quotaFailure(out.String()+"\n"+stderr.String(), trace.auth)
		}
		if runErr == nil {
			return out.Bytes(), trace, nil
		}
		return nil, trace, errors.New("agy could not complete the request")
	case <-ctx.Done():
		return nil, traceResult{}, ctx.Err()
	case <-time.After(time.Second):
		return nil, traceResult{}, ErrIsolation
	}
}

func quotaFailure(diagnostic string, authTrace bool) error {
	if authTrace || requiresLogin(diagnostic) {
		return ErrAuthentication
	}
	text := strings.ToLower(diagnostic)
	if rateLimitCode.MatchString(text) {
		return ErrRateLimited
	}
	for _, marker := range []string{"rate limit", "too many requests", "resource_exhausted", "http 429", "status code 429"} {
		if strings.Contains(text, marker) {
			return ErrRateLimited
		}
	}
	for _, marker := range []string{"no such host", "network is unreachable", "connection refused", "connection reset", "i/o timeout"} {
		if strings.Contains(text, marker) {
			return ErrNetwork
		}
	}
	return errors.New("agy could not complete the request")
}

func profileEnv(base []string, home string) []string {
	var env []string
	for _, entry := range base {
		key, _, _ := strings.Cut(entry, "=")
		key = strings.ToUpper(key)
		switch key {
		case "HOME", "USERPROFILE", "HOMEDRIVE", "HOMEPATH", "TMP", "TEMP", "TMPDIR", "CLOUD_CODE_URL", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME":
			continue
		}
		if strings.HasPrefix(key, "AGY_") || strings.HasPrefix(key, "GEMINI_") ||
			strings.HasPrefix(key, "GOOGLE_") || strings.HasPrefix(key, "SSH_") {
			continue
		}
		env = append(env, entry)
	}
	return append(env,
		"HOME="+home, "USERPROFILE="+home, "GEMINI_HOME="+filepath.Join(home, ".gemini"),
		"TEMP="+home, "TMP="+home, "TMPDIR="+home,
		"AGY_CLI_FORCE_FILE_TOKEN_STORAGE=1", "AGY_CLI_DISABLE_AUTO_UPDATE=true",
	)
}

func requiresLogin(input string) bool {
	s := strings.ToLower(input)
	for _, marker := range []string{
		"not authenticated", "authentication required", "not logged in", "please sign in", "sign-in required",
		"no credentials", "no valid credentials", "login required", "invalid_grant", "invalid_rapt",
		"token has been expired or revoked", "token has been revoked", "token is revoked", "refresh token expired", "refresh token has expired",
	} {
		if strings.Contains(s, marker) {
			return true
		}
	}
	return false
}

func failedUsageEnvelope(out []byte) bool {
	var envelope struct{ Status string }
	err := json.Unmarshal(bytes.TrimPrefix(out, []byte{0xef, 0xbb, 0xbf}), &envelope)
	return err == nil && envelope.Status != "" && envelope.Status != "SUCCESS"
}

type cappedBuffer struct {
	buf       bytes.Buffer
	truncated bool
}

func (b *cappedBuffer) Bytes() []byte  { return b.buf.Bytes() }
func (b *cappedBuffer) String() string { return b.buf.String() }

func (b *cappedBuffer) Write(p []byte) (int, error) {
	n := len(p)
	space := (1 << 20) - b.buf.Len()
	if n > space {
		b.truncated = true
		p = p[:space]
	}
	_, _ = b.buf.Write(p)
	return n, nil
}

var _ io.Writer = (*cappedBuffer)(nil)

func parseQuota(out []byte) (Snapshot, error) {
	var envelope struct {
		Status  string `json:"status"`
		Command struct {
			Name string `json:"name"`
			Data struct {
				Groups *[]struct {
					Name    string `json:"name"`
					Buckets []struct {
						ID        string   `json:"id"`
						Name      string   `json:"name"`
						Window    string   `json:"window"`
						Fraction  *float64 `json:"remaining_fraction"`
						Count     *int64   `json:"remaining_count"`
						Reset     string   `json:"reset_time"`
						Disabled  bool     `json:"disabled"`
						Exhausted bool     `json:"exhausted"`
					} `json:"buckets"`
				} `json:"groups"`
			} `json:"data"`
		} `json:"command"`
	}
	if err := json.Unmarshal(bytes.TrimPrefix(out, []byte{0xef, 0xbb, 0xbf}), &envelope); err != nil ||
		envelope.Status != "SUCCESS" || envelope.Command.Name != "usage" || envelope.Command.Data.Groups == nil {
		return Snapshot{}, ErrSchema
	}
	snapshot := Snapshot{FetchedAt: time.Now().UTC(), Groups: []Group{}}
	for _, entry := range *envelope.Command.Data.Groups {
		group := Group{Name: cleanLabel(entry.Name), Buckets: []Bucket{}}
		for _, item := range entry.Buckets {
			bucket := Bucket{
				Name: cleanLabel(item.Name), Window: cleanLabel(item.Window), Fraction: item.Fraction,
				Count: item.Count, Disabled: item.Disabled, Exhausted: item.Exhausted,
			}
			if bucket.Name == "" {
				bucket.Name = cleanLabel(item.ID)
			}
			if item.Fraction != nil && (*item.Fraction < 0 || *item.Fraction > 1) || item.Count != nil && *item.Count < 0 {
				return Snapshot{}, ErrSchema
			}
			if item.Reset != "" {
				reset, err := time.Parse(time.RFC3339Nano, item.Reset)
				if err != nil {
					return Snapshot{}, ErrSchema
				}
				bucket.Reset = &reset
			}
			group.Buckets = append(group.Buckets, bucket)
		}
		snapshot.Groups = append(snapshot.Groups, group)
	}
	return snapshot, nil
}

func cleanLabel(text string) string {
	var out strings.Builder
	for _, r := range text {
		if !unicode.IsControl(r) && !unicode.Is(unicode.Cf, r) {
			out.WriteRune(r)
		}
		if out.Len() >= 160 {
			break
		}
	}
	return strings.TrimSpace(out.String())
}
