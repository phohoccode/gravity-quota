package agy

import "testing"

func TestReleaseDownloadsStayOnGoogleArtifactHost(t *testing.T) {
	for _, test := range []struct {
		address string
		want    bool
	}{
		{"https://storage.googleapis.com/antigravity/agy.exe", true},
		{"https://storage.googleapis.com:443/antigravity/agy.exe", true},
		{"http://storage.googleapis.com/antigravity/agy.exe", false},
		{"https://attacker.example/agy.exe", false},
		{"https://storage.googleapis.com.attacker.example/agy.exe", false},
		{"https://storage.googleapis.com:8443/agy.exe", false},
		{"https://user@storage.googleapis.com/agy.exe", false},
	} {
		if got := trustedReleaseURL(test.address); got != test.want {
			t.Errorf("trustedReleaseURL(%q) = %t, want %t", test.address, got, test.want)
		}
	}
}
