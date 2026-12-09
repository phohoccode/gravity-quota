// Package release prepares build inputs. It is never imported by the application.
package release

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"gravityquota/internal/buildinfo"
)

const ResourceTool = "github.com/tc-hib/go-winres@v0.3.3"

var semver = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)

// NumericVersion maps SemVer to the PE numeric tuple; the complete SemVer is
// retained in string properties. Pre-release is represented by VS_FF_PRERELEASE.
func NumericVersion(version string) (string, bool, error) {
	m := semver.FindStringSubmatch(version)
	if m == nil {
		return "", false, errors.New("version must be semantic major.minor.patch[-prerelease][+build]")
	}
	for _, part := range m[1:4] {
		if _, err := strconv.ParseUint(part, 10, 16); err != nil {
			return "", false, errors.New("PE version components must fit uint16")
		}
	}
	for _, part := range strings.Split(m[4], ".") {
		if len(part) > 1 && part[0] == '0' {
			if strings.Trim(part, "0123456789") == "" {
				return "", false, errors.New("numeric prerelease identifiers cannot have leading zeros")
			}
		}
	}
	return strings.Join(m[1:4], ".") + ".0", m[4] != "", nil
}

func Resources(info buildinfo.Info, icon string) (map[string]any, error) {
	numeric, pre, err := NumericVersion(info.Version)
	if err != nil {
		return nil, err
	}
	flags := ""
	if pre {
		flags = "Prerelease"
	}
	resources := map[string]any{"RT_VERSION": map[string]any{"#1": map[string]any{"0000": map[string]any{
		"fixed": map[string]any{"file_version": numeric, "product_version": numeric, "flags": flags},
		"info": map[string]any{"0409": map[string]string{
			"CompanyName": info.Publisher, "FileDescription": buildinfo.FileDescription, "ProductName": info.ProductName,
			"FileVersion": info.Version, "ProductVersion": info.Version, "LegalCopyright": buildinfo.CopyrightNotice(false),
			"OriginalFilename": info.ExecutableName, "InternalName": info.ProductName,
		}},
	}}}}
	if icon != "" {
		abs, err := filepath.Abs(icon)
		if err != nil {
			return nil, err
		}
		if err := ValidateIcon(abs); err != nil {
			return nil, err
		}
		resources["RT_GROUP_ICON"] = map[string]any{"APP": map[string]string{"0000": abs}}
	}
	return resources, nil
}

// ValidateIcon requires every release size and rejects truncated image ranges.
func ValidateIcon(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(b) < 6 || binary.LittleEndian.Uint16(b) != 0 || binary.LittleEndian.Uint16(b[2:]) != 1 {
		return errors.New("icon must be an ICO file")
	}
	n := int(binary.LittleEndian.Uint16(b[4:]))
	if n < 1 || len(b) < 6+16*n {
		return errors.New("truncated ICO directory")
	}
	sizes := map[int]bool{}
	for i := range n {
		e := b[6+i*16:]
		w, h := int(e[0]), int(e[1])
		if w == 0 {
			w = 256
		}
		if h == 0 {
			h = 256
		}
		if w != h {
			return errors.New("icon images must be square")
		}
		size, offset := uint64(binary.LittleEndian.Uint32(e[8:])), uint64(binary.LittleEndian.Uint32(e[12:]))
		if size == 0 || offset < uint64(6+16*n) || offset+size > uint64(len(b)) {
			return errors.New("invalid ICO image range")
		}
		sizes[w] = true
	}
	for _, size := range []int{16, 24, 32, 48, 64, 128, 256} {
		if !sizes[size] {
			return fmt.Errorf("approved icon is missing %dx%d", size, size)
		}
	}
	return nil
}

func WriteJSON(path string, value any) error {
	b, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0644)
}
