package release

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"gravityquota/internal/buildinfo"
)

func TestSemanticPEVersions(t *testing.T) {
	for _, version := range []string{"0.2.0", "0.2.0-rc.1", "0.2.0+build.7", "65535.65535.65535"} {
		numeric, pre, err := NumericVersion(version)
		if err != nil || numeric == "" || (version == "0.2.0-rc.1" && !pre) {
			t.Fatalf("%s: %s %t %v", version, numeric, pre, err)
		}
	}
	for _, version := range []string{"dev", "v0.2.0", "01.2.3", "0.2.0-01", "0.2.0-", "65536.0.0", "0.2.0\n-Xbad"} {
		if _, _, err := NumericVersion(version); err == nil {
			t.Fatalf("invalid version accepted %q", version)
		}
	}
}
func TestResourcesMatchIdentity(t *testing.T) {
	info := buildinfo.Current()
	info.Version = "0.2.0-rc.1"
	resources, err := Resources(info, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(resources) != 1 || resources["RT_MANIFEST"] != nil || resources["RT_GROUP_ICON"] != nil {
		t.Fatal("unapproved resource added")
	}
	version := resources["RT_VERSION"].(map[string]any)["#1"].(map[string]any)["0000"].(map[string]any)
	properties := version["info"].(map[string]any)["0409"].(map[string]string)
	if properties["CompanyName"] != info.Publisher || properties["ProductVersion"] != info.Version || properties["LegalCopyright"] != buildinfo.CopyrightNotice(false) || properties["OriginalFilename"] != info.ExecutableName {
		t.Fatal("resource identity mismatch")
	}
	if version["fixed"].(map[string]any)["flags"] != "Prerelease" {
		t.Fatal("prerelease flag missing")
	}
}
func TestIconRequirements(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.ico")
	if err := os.WriteFile(path, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if ValidateIcon(path) == nil {
		t.Fatal("invalid ICO accepted")
	}
	sizes := []int{16, 24, 32, 48, 64, 128, 256}
	header := 6 + 16*len(sizes)
	data := make([]byte, header+len(sizes))
	binary.LittleEndian.PutUint16(data[2:], 1)
	binary.LittleEndian.PutUint16(data[4:], uint16(len(sizes)))
	for i, size := range sizes {
		entry := data[6+16*i:]
		entry[0], entry[1] = byte(size%256), byte(size%256)
		binary.LittleEndian.PutUint32(entry[8:], 1)
		binary.LittleEndian.PutUint32(entry[12:], uint32(header+i))
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateIcon(path); err != nil {
		t.Fatal(err)
	}
	data[6] = 12
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if ValidateIcon(path) == nil {
		t.Fatal("missing required size accepted")
	}
}
