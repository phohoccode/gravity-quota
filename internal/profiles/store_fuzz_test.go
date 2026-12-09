package profiles

import (
	"path/filepath"
	"testing"
)

func FuzzProfileName(f *testing.F) {
	for _, seed := range []string{"personal", "a", "0", "work-1", "../alpha", "-bad", "Upper", "équipe", "a\\b", "a\x1b"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, name string) {
		root := filepath.Join("audit-root", "managed")
		profile, err := (Store{Root: root}).profile(name)
		valid := profileName.MatchString(name)
		if valid != (err == nil) {
			t.Fatalf("profile(%q) error = %v; accepted=%t", name, err, err == nil)
		}
		if valid && profile.Path != filepath.Join(root, "p-"+name) {
			t.Fatalf("profile path escaped its root: %q", profile.Path)
		}
	})
}
