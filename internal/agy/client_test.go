package agy

import (
	"bytes"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestDefaultWindowsLookupDoesNotTrustPATH(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows executable discovery policy")
	}
	local := filepath.Join(t.TempDir(), "user-local-app-data")
	t.Setenv("LOCALAPPDATA", local)
	want := []string{filepath.Join(local, "agy", "bin", "agy.exe")}
	if got := candidates(""); !reflect.DeepEqual(got, want) {
		t.Fatalf("default Windows executable candidates = %v, want %v", got, want)
	}
	custom := filepath.Join(local, "custom", "agy.exe")
	if got := candidates(custom); !reflect.DeepEqual(got, []string{custom}) {
		t.Fatalf("explicit executable path = %v, want %q", got, custom)
	}
}

func TestCappedBufferBoundsProviderOutput(t *testing.T) {
	var output cappedBuffer
	input := bytes.Repeat([]byte("x"), (1<<20)+1)
	n, err := output.Write(input)
	if err != nil || n != len(input) || output.buf.Len() != 1<<20 || !output.truncated {
		t.Fatalf("capped write = (%d, %v), stored %d bytes, truncated=%t", n, err, output.buf.Len(), output.truncated)
	}
	if n, err := output.Write([]byte("y")); err != nil || n != 1 || output.buf.Len() != 1<<20 {
		t.Fatalf("write after cap = (%d, %v), stored %d bytes", n, err, output.buf.Len())
	}
}

func TestProfileEnvironmentDoesNotInheritHostStorageOrCredentials(t *testing.T) {
	base := []string{
		"PATH=/trusted-system-path",
		"HOME=C:\\host-home",
		"USERPROFILE=C:\\host-profile",
		"HOMEDRIVE=C:",
		"HOMEPATH=\\host-profile",
		"TMP=C:\\host-temp",
		"TEMP=C:\\host-temp",
		"TMPDIR=C:\\host-temp",
		"XDG_CONFIG_HOME=C:\\host-config",
		"XDG_DATA_HOME=C:\\host-data",
		"XDG_CACHE_HOME=C:\\host-cache",
		"XDG_STATE_HOME=C:\\host-state",
		"XDG_RUNTIME_DIR=C:\\host-runtime",
		"GEMINI_HOME=C:\\host-gemini",
		"GEMINI_API_KEY=mock-secret",
		"GOOGLE_APPLICATION_CREDENTIALS=C:\\host-adc.json",
		"SSH_AUTH_SOCK=C:\\host-ssh-agent",
		"UNRELATED_SETTING=preserved",
	}
	result := profileEnv(base, filepath.Join("C:\\profiles", "profile-a"))
	got := make(map[string]string, len(result))
	for _, entry := range result {
		key, value, ok := strings.Cut(entry, "=")
		if !ok {
			t.Fatalf("invalid environment entry %q", entry)
		}
		got[strings.ToUpper(key)] = value
	}
	for _, key := range []string{
		"HOMEDRIVE", "HOMEPATH", "CLOUD_CODE_URL",
		"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME", "XDG_RUNTIME_DIR",
		"GEMINI_API_KEY", "GOOGLE_APPLICATION_CREDENTIALS", "SSH_AUTH_SOCK",
	} {
		if _, ok := got[key]; ok {
			t.Errorf("inherited host-specific environment key %s", key)
		}
	}
	for key, want := range map[string]string{
		"HOME":                             filepath.Join("C:\\profiles", "profile-a"),
		"USERPROFILE":                      filepath.Join("C:\\profiles", "profile-a"),
		"TEMP":                             filepath.Join("C:\\profiles", "profile-a"),
		"TMP":                              filepath.Join("C:\\profiles", "profile-a"),
		"TMPDIR":                           filepath.Join("C:\\profiles", "profile-a"),
		"GEMINI_HOME":                      filepath.Join("C:\\profiles", "profile-a", ".gemini"),
		"AGY_CLI_FORCE_FILE_TOKEN_STORAGE": "1",
		"AGY_CLI_DISABLE_AUTO_UPDATE":      "true",
		"UNRELATED_SETTING":                "preserved",
		"PATH":                             "/trusted-system-path",
	} {
		if got[key] != want {
			t.Errorf("profile environment %s = %q, want %q", key, got[key], want)
		}
	}
}
