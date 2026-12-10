package agy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

func TestMain(m *testing.M) {
	switch os.Getenv("GQ_MOCK_AGY_SCENARIO") {
	case "":
		os.Exit(m.Run())
	case "abrupt-parent":
		if err := os.Setenv("GQ_MOCK_AGY_SCENARIO", "hung"); err != nil {
			os.Exit(2)
		}
		client := Client{path: os.Args[0]}
		_, _, _ = client.Usage(context.Background(), os.Getenv("GQ_AUDIT_PARENT_HOME"))
		os.Exit(1)
	case "hung-root":
		child := exec.Command(os.Args[0])
		child.Env = append(os.Environ(), "GQ_MOCK_AGY_SCENARIO=hung-child")
		if err := child.Start(); err != nil {
			os.Exit(2)
		}
		_ = child.Wait()
		os.Exit(1)
	case "hung-child":
		if err := os.WriteFile(os.Getenv("GQ_MOCK_AGY_CHILD_PID"), []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
			os.Exit(2)
		}
		time.Sleep(time.Minute)
		os.Exit(1)
	default:
		os.Exit(mockAgy(os.Getenv("GQ_MOCK_AGY_SCENARIO")))
	}
}

func mockAgy(scenario string) int {
	if len(os.Args) == 4 && os.Args[1] == "acp" && os.Args[2] == "--log-file" {
		return mockACP(scenario)
	}
	if scenario == "cli" && len(os.Args) > 1 {
		switch os.Args[1] {
		case "--version":
			fmt.Fprintln(os.Stdout, "1.5.27")
			return 0
		case "usage":
			fmt.Fprintln(os.Stdout, mockQuota())
			return 0
		}
	}
	if len(os.Args) < 3 || os.Args[1] != "--log-file" {
		return 2
	}
	if len(os.Args) != 5 || os.Args[3] != "usage" || os.Args[4] != "--json" {
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	pipe, err := winio.DialPipeContext(ctx, os.Args[2])
	if err != nil {
		return 2
	}
	defer pipe.Close()
	if scenario != "unverified" {
		fmt.Fprintln(pipe, "composite_token_storage.go: Using file-based token storage")
	}
	switch scenario {
	case "refresh-success":
		fmt.Fprintln(pipe, "server_oauth.go: applyAuthResult: email=mock@example.invalid")
		fmt.Fprintln(os.Stdout, mockQuota())
		return 0
	case "cli":
		home, err := os.Getwd()
		if err != nil {
			return 2
		}
		if len(os.Args) == 3 {
			if err := mockSession(home); err != nil {
				return 2
			}
		} else {
			name := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(filepath.Base(home), "p-"), ".migrate-"), ".login-")
			fmt.Fprintf(pipe, "server_oauth.go: applyAuthResult: email=%s@example.invalid\n", name)
			fmt.Fprintln(os.Stdout, mockQuota())
		}
		return 0
	case "revoked", "unverified":
		fmt.Fprintln(pipe, "server_oauth.go: refresh failed: invalid_grant (mock-private-diagnostic)")
	case "refresh-expired":
		fmt.Fprintln(os.Stdout, `{"status":"ERROR","message":"refresh token has expired"}`)
		return 0 // Some command envelopes can report failure with a successful process exit.
	case "offline":
		fmt.Fprintln(os.Stderr, "dial: network is unreachable (mock-private-diagnostic)")
	case "rate-limit":
		fmt.Fprintln(os.Stdout, `{"status":"ERROR","code":429}`)
		return 0
	case "access-expired":
		fmt.Fprintln(os.Stderr, "access token expired")
	case "hung":
		if path := os.Getenv("GQ_MOCK_AGY_CHILD_PID"); path != "" {
			if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
				return 2
			}
		}
		time.Sleep(time.Minute)
	}
	return 1
}

func mockACP(scenario string) int {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	pipe, err := winio.DialPipeContext(ctx, os.Args[3])
	if err != nil {
		return 2
	}
	defer pipe.Close()
	decoder := json.NewDecoder(os.Stdin)
	var request struct {
		ID     int    `json:"id"`
		Method string `json:"method"`
		Params struct {
			MethodID string `json:"methodId"`
		} `json:"params"`
	}
	if decoder.Decode(&request) != nil || request.ID != 1 || request.Method != "initialize" {
		return 2
	}
	if scenario == "acp-unsupported" {
		fmt.Fprintln(os.Stdout, `{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":1,"authMethods":[]}}`)
		return 0
	}
	fmt.Fprintln(os.Stdout, `{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":1,"authMethods":[{"id":"oauth-personal"}]}}`)
	if decoder.Decode(&request) != nil || request.ID != 2 || request.Method != "authenticate" || request.Params.MethodID != "oauth-personal" {
		return 2
	}
	switch scenario {
	case "acp-cancelled":
		fmt.Fprintln(os.Stdout, `{"jsonrpc":"2.0","id":2,"error":{"code":-32800,"message":"private cancellation detail"}}`)
		return 0
	case "acp-hung":
		time.Sleep(time.Minute)
		return 1
	case "acp-exited":
		return 1
	}
	home, err := os.Getwd()
	if err != nil || os.Getenv("AGY_CLI_FORCE_FILE_TOKEN_STORAGE") != "1" || mockSession(home) != nil {
		return 2
	}
	fmt.Fprintln(pipe, "composite_token_storage.go: Using file-based token storage")
	fmt.Fprintln(pipe, "server_oauth.go: applyAuthResult: email=mock@example.invalid")
	fmt.Fprintln(os.Stdout, `{"jsonrpc":"2.0","id":2,"result":{}}`)
	// Wait for the client to finish the protocol by closing stdin.
	_ = decoder.Decode(&request)
	return 0
}

func TestBrowserSignInUsesACP(t *testing.T) {
	for _, tt := range []struct {
		scenario string
		want     error
	}{
		{"cli", nil},
		{"acp-unsupported", ErrLoginUnsupported},
		{"acp-cancelled", context.Canceled},
		{"acp-hung", context.DeadlineExceeded},
		{"acp-exited", ErrLoginProcess},
	} {
		t.Run(tt.scenario, func(t *testing.T) {
			client, dir := mockRuntime(t)
			t.Setenv("GQ_MOCK_AGY_SCENARIO", tt.scenario)
			// The race-instrumented helper also needs process startup/exit time.
			// Keep the deliberately hung scenario's cancellation budget unchanged.
			budget := 5 * time.Second
			if tt.scenario == "acp-hung" {
				budget = 2 * time.Second
			}
			ctx, cancel := context.WithTimeout(context.Background(), budget)
			defer cancel()
			identity, err := client.Login(ctx, dir)
			if !errors.Is(err, tt.want) || (identity != "") != (tt.want == nil) {
				t.Fatalf("signed in with verified identity = %t, error = %v, want %v", identity != "", err, tt.want)
			}
		})
	}
}

func mockQuota() string {
	reset := time.Now().UTC().Add(30 * time.Minute).Format(time.RFC3339)
	return fmt.Sprintf(`{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"mock group","buckets":[{"id":"mock","name":"Five Hour Limit","window":"5h","remaining_fraction":0.75,"reset_time":%q}]}]}}}`, reset)
}

func TestMockAgyInterpretsRuntimeFailures(t *testing.T) {
	client, dir := mockRuntime(t)
	for _, tt := range []struct {
		scenario string
		want     error
	}{
		{"refresh-success", nil},
		{"revoked", ErrAuthentication},
		{"refresh-expired", ErrAuthentication},
		{"unverified", ErrIsolation},
		{"offline", ErrNetwork},
		{"rate-limit", ErrRateLimited},
		{"access-expired", errors.New("agy could not complete the request")},
	} {
		t.Run(tt.scenario, func(t *testing.T) {
			t.Setenv("GQ_MOCK_AGY_SCENARIO", tt.scenario)
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			snapshot, identity, err := client.Usage(ctx, dir)
			if tt.want == nil {
				if err != nil || len(snapshot.Groups) != 1 || identity == "" {
					t.Fatalf("mock successful refresh was not verified: %v", err)
				}
			} else if err == nil || (!errors.Is(err, tt.want) && err.Error() != tt.want.Error()) {
				t.Fatalf("sanitized error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestHungAgyCleansUpDescendants(t *testing.T) {
	t.Setenv("GQ_MOCK_AGY_SCENARIO", "hung-root")
	pidFile := filepath.Join(t.TempDir(), "mock-child-pid")
	t.Setenv("GQ_MOCK_AGY_CHILD_PID", pidFile)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- runCommand(exec.CommandContext(ctx, os.Args[0])) }()
	var pid uint64
	for pid == 0 && ctx.Err() == nil {
		if body, err := os.ReadFile(pidFile); err == nil {
			pid, _ = strconv.ParseUint(string(body), 10, 32)
		}
		if pid == 0 {
			time.Sleep(25 * time.Millisecond)
		}
	}
	if pid == 0 {
		t.Fatal("mock descendant never started")
	}
	process, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(process)
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("hung subprocess returned success")
		}
	case <-time.After(4 * time.Second):
		t.Fatal("hung subprocess was not reaped")
	}
	if status, err := windows.WaitForSingleObject(process, 1000); status != windows.WAIT_OBJECT_0 || err != nil {
		t.Fatalf("hung descendant was not reaped: %d, %v", status, err)
	}
}

func TestAbnormalGravityQuotaExitCleansUpAgy(t *testing.T) {
	home := t.TempDir()
	if err := mockSession(home); err != nil {
		t.Fatal(err)
	}
	pidFile := filepath.Join(t.TempDir(), "agy-child-pid")
	parent := exec.Command(os.Args[0], "-test.run=^TestAbnormalGravityQuotaExitCleansUpAgy$")
	parent.Env = append(os.Environ(),
		"GQ_MOCK_AGY_SCENARIO=abrupt-parent",
		"GQ_MOCK_AGY_CHILD_PID="+pidFile,
		"GQ_AUDIT_PARENT_HOME="+home,
	)
	if err := parent.Start(); err != nil {
		t.Fatal("start isolated parent process")
	}
	var childPID uint64
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if body, err := os.ReadFile(pidFile); err == nil {
			childPID, _ = strconv.ParseUint(string(body), 10, 32)
			if childPID != 0 {
				break
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	if childPID == 0 {
		_ = parent.Process.Kill()
		_ = parent.Wait()
		t.Fatal("agy child did not start before parent termination")
	}
	child, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(childPID))
	if err != nil {
		_ = parent.Process.Kill()
		_ = parent.Wait()
		t.Fatal("open isolated agy child process")
	}
	defer windows.CloseHandle(child)
	if err := parent.Process.Kill(); err != nil {
		t.Fatal("terminate the isolated GravityQuota process")
	}
	_ = parent.Wait()
	if status, err := windows.WaitForSingleObject(child, 5000); status != windows.WAIT_OBJECT_0 || err != nil {
		t.Fatalf("agy child survived abnormal GravityQuota exit: status=%d error=%v", status, err)
	}
}

func TestRepeatedHungRequestsReleaseGoroutines(t *testing.T) {
	client, dir := mockRuntime(t)
	t.Setenv("GQ_MOCK_AGY_SCENARIO", "hung")
	tryTimeout := func() {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		_, _, err := client.Usage(ctx, dir)
		cancel()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("hung usage returned %v", err)
		}
	}
	// Windows lazily adds I/O completion workers and their native handles as
	// canceled subprocess traffic ramps up. Warm until two full batches plateau.
	stableWarmBatches, warmBatches := 0, 0
	for warmBatches < 16 && stableWarmBatches < 2 {
		baseline := handleCount(t)
		for range 24 {
			tryTimeout()
		}
		runtime.GC()
		current := waitForStableHandles(t, 15*time.Second)
		if current == baseline {
			stableWarmBatches++
		} else {
			stableWarmBatches = 0
		}
		warmBatches++
		t.Logf("Windows cancellation warm-up batch %d: handles %d to %d, stable batches %d",
			warmBatches, baseline, current, stableWarmBatches)
	}
	if stableWarmBatches < 2 {
		t.Fatalf("Windows handles did not plateau after %d warm-up batches", warmBatches)
	}
	var before, after runtime.MemStats
	for range 3 {
		runtime.GC()
		runtime.ReadMemStats(&before)
		baseline, handles := runtime.NumGoroutine(), handleCount(t)
		for range 24 {
			tryTimeout()
		}
		runtime.GC()
		goroutines, remaining := waitForRequestCleanup(t, baseline, handles)
		runtime.ReadMemStats(&after)
		heapChange := int64(after.HeapAlloc) - int64(before.HeapAlloc)
		if heapChange > 1<<20 {
			t.Fatalf("24 canceled requests increased post-GC live heap by %d bytes", heapChange)
		}
		t.Logf("24 canceled requests after %d warm-up batches: goroutines %d to %d, handles %d to %d, post-GC heap change %d bytes",
			warmBatches, baseline, goroutines, handles, remaining, heapChange)
		if goroutines <= baseline && remaining <= handles {
			return
		}
	}
	t.Fatal("no stable goroutine and handle count across three cancellation batches")
}

func waitForRequestCleanup(t *testing.T, goroutines int, handles uint32) (int, uint32) {
	t.Helper()
	started := time.Now()
	deadline := started.Add(5 * time.Second)
	for {
		runtime.GC()
		currentGoroutines, currentHandles := runtime.NumGoroutine(), handleCount(t)
		if currentGoroutines <= goroutines && currentHandles <= handles {
			if elapsed := time.Since(started); elapsed > 100*time.Millisecond {
				t.Logf("Windows handles settled after %s", elapsed.Round(time.Millisecond))
			}
			return currentGoroutines, currentHandles
		}
		if !time.Now().Before(deadline) {
			return currentGoroutines, currentHandles
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func waitForStableHandles(t *testing.T, limit time.Duration) uint32 {
	t.Helper()
	started := time.Now()
	last := handleCount(t)
	stableSince := started
	for time.Since(started) < limit {
		time.Sleep(25 * time.Millisecond)
		current := handleCount(t)
		if current != last {
			last, stableSince = current, time.Now()
			continue
		}
		if time.Since(stableSince) >= time.Second {
			return current
		}
	}
	t.Fatalf("Windows handle count did not stabilize within %s (last count %d)", limit, last)
	return last
}

var getProcessHandleCount = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetProcessHandleCount")

func handleCount(t *testing.T) uint32 {
	t.Helper()
	var count uint32
	ret, _, err := getProcessHandleCount.Call(uintptr(windows.CurrentProcess()), uintptr(unsafe.Pointer(&count)))
	if ret == 0 {
		t.Fatalf("get process handle count: %v", err)
	}
	return count
}

func mockRuntime(t *testing.T) (Client, string) {
	t.Helper()
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := mockSession(dir); err != nil {
		t.Fatal(err)
	}
	return Client{path: binary}, dir
}

func mockSession(dir string) error {
	config := filepath.Join(dir, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(config, 0700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(config, "antigravity-oauth-token"), []byte("fixture, not a credential"), 0600)
}
