// Command notices preserves upstream license texts from the exact module graph.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"gravityquota/internal/release"
)

type module struct {
	Path, Version, Dir string
	Error              *struct{ Err string }
}
type record struct {
	module
	Scope string
	Texts map[string]string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func command(goPath, dir string, args ...string) ([]byte, error) {
	c := exec.Command(goPath, args...)
	c.Dir = dir
	c.Stderr = os.Stderr
	return c.Output()
}
func modules(goPath, dir string) ([]module, error) {
	var b []byte
	var err error
	if dir == "" {
		b, err = command(goPath, dir, "list", "-m", "-mod=readonly", "-json", "all")
	} else {
		b, err = command(goPath, dir, "mod", "download", "-json", "all")
	}
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	var list []module
	for {
		var m module
		err := dec.Decode(&m)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if m.Error != nil {
			return nil, fmt.Errorf("%s: %s", m.Path, m.Error.Err)
		}
		if m.Version == "" {
			continue
		}
		if m.Dir == "" {
			data, err := command(goPath, os.TempDir(), "mod", "download", "-json", m.Path+"@"+m.Version)
			if err != nil {
				return nil, err
			}
			if err := json.Unmarshal(data, &m); err != nil {
				return nil, err
			}
			if m.Error != nil {
				return nil, fmt.Errorf("%s: %s", m.Path, m.Error.Err)
			}
		}
		list = append(list, m)
	}
	return list, nil
}
func texts(dir string) (map[string]string, error) {
	result := map[string]string{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		name := strings.ToUpper(e.Name())
		if !e.IsDir() && (strings.HasPrefix(name, "LICENSE") || strings.HasPrefix(name, "COPYING") || name == "NOTICE" || name == "PATENTS") {
			b, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				return nil, err
			}
			result[e.Name()] = string(b)
		}
	}
	// Apache projects often keep author attribution in source headers rather than LICENSE.
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") {
			data, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				return nil, err
			}
			header, _, _ := strings.Cut(string(data), "package ")
			if len(header) < 6000 && strings.Contains(header, "Copyright ") {
				result["Source attribution: "+e.Name()] = header
				break
			}
		}
	}
	if len(result) == 0 {
		b, err := os.ReadFile(filepath.Join(dir, "README.md"))
		if err != nil {
			return nil, fmt.Errorf("no license evidence in %s", dir)
		}
		result["README.md (license evidence; full license text missing)"] = string(b)
	}
	return result, nil
}
func classification(t map[string]string) string {
	if readme, ok := t["README.md (license evidence; full license text missing)"]; ok && strings.Contains(readme, "## License\n\nMIT") {
		return "MIT declared in README; full license text missing"
	}
	all := ""
	for _, s := range t {
		all += "\n" + s
	}
	lower := strings.ToLower(all)
	var found []string
	if strings.Contains(lower, "permission is hereby granted, free of charge") {
		found = append(found, "MIT")
	}
	if strings.Contains(lower, "apache license") && strings.Contains(lower, "version 2.0") {
		found = append(found, "Apache-2.0")
	}
	if strings.Contains(strings.Join(strings.Fields(lower), " "), "permission to use, copy, modify, and/or distribute this software") {
		if strings.Contains(lower, "permission notice appear in all copies") {
			found = append(found, "ISC")
		} else {
			found = append(found, "ISC-style permissive variant (see text)")
		}
	}
	if strings.Contains(lower, "redistribution and use in source and binary forms") {
		if strings.Contains(lower, "neither the name") {
			found = append(found, "BSD-3-Clause")
		} else {
			found = append(found, "BSD-2-Clause (see text)")
		}
	}
	if len(found) == 0 {
		return "REVIEW REQUIRED (see evidence)"
	}
	return strings.Join(found, "; ")
}
func copyrightOwner(t map[string]string) string {
	if readme, ok := t["README.md (license evidence; full license text missing)"]; ok {
		_, author, found := strings.Cut(readme, "## Author\n\n")
		if found {
			return "README author: " + strings.TrimSpace(author)
		}
	}
	var names []string
	for name := range t {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		for _, line := range strings.Split(t[name], "\n") {
			l := strings.ToLower(line)
			clean := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "/>* "))
			if strings.HasPrefix(clean, "Copyright ") && !strings.Contains(line, "[yyyy]") && !strings.Contains(l, "copyright notice") && len(line) < 180 && !strings.Contains(l, "copyright license") && !strings.Contains(l, "copyright owner") {
				return strings.ReplaceAll(strings.TrimSpace(line), "|", "/")
			}
		}
	}
	return "Not explicitly named in license; see evidence"
}
func run() error {
	out := flag.String("out", "THIRD_PARTY_NOTICES.md", "notice output")
	goPath := flag.String("go", "go", "Go toolchain")
	flag.Parse()
	runtimeModules, err := modules(*goPath, "")
	if err != nil {
		return err
	}
	linked, err := command(*goPath, "", "list", "-deps", "-f", "{{if .Module}}{{.Module.Path}}{{end}}", "./cmd/gq")
	if err != nil {
		return err
	}
	runtimeSet := map[string]bool{}
	for _, p := range strings.Fields(string(linked)) {
		runtimeSet[p] = true
	}
	var records []record
	for _, m := range runtimeModules {
		t, err := texts(m.Dir)
		if err != nil {
			return err
		}
		scope := "Application graph (test/tool/support; not necessarily linked)"
		if runtimeSet[m.Path] {
			scope = "Application dependency (linked Windows graph)"
		}
		records = append(records, record{m, scope, t})
	}
	// Audit checksum-only versions too, without treating them as linked dependencies.
	seen := map[string]bool{}
	for _, m := range runtimeModules {
		seen[m.Path+"@"+m.Version] = true
	}
	sums, err := os.ReadFile("go.sum")
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(sums), "\n") {
		f := strings.Fields(line)
		if len(f) != 3 {
			continue
		}
		version := strings.TrimSuffix(f[1], "/go.mod")
		key := f[0] + "@" + version
		if seen[key] {
			continue
		}
		seen[key] = true
		data, err := command(*goPath, os.TempDir(), "mod", "download", "-json", key)
		if err != nil {
			return err
		}
		var m module
		if err := json.Unmarshal(data, &m); err != nil {
			return err
		}
		if m.Error != nil {
			return fmt.Errorf("%s: %s", key, m.Error.Err)
		}
		t, err := texts(m.Dir)
		if err != nil {
			return err
		}
		records = append(records, record{m, "Checksum-only go.sum entry (not selected/linked)", t})
	}
	// The resource compiler is pinned and isolated from application go.mod.
	temp, err := os.MkdirTemp("", "gq-notices-tool-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	tool, version, _ := strings.Cut(release.ResourceTool, "@")
	if err := os.WriteFile(filepath.Join(temp, "go.mod"), []byte("module release-notice-audit\n\ngo 1.25.0\n\nrequire "+tool+" "+version+"\n"), 0600); err != nil {
		return err
	}
	toolModules, err := modules(*goPath, temp)
	if err != nil {
		return err
	}
	for _, m := range toolModules {
		t, err := texts(m.Dir)
		if err != nil {
			return err
		}
		records = append(records, record{m, "Build tool only (not linked into gq.exe)", t})
	}
	sort.Slice(records, func(i, j int) bool {
		a, b := records[i], records[j]
		return a.Path+a.Version+a.Scope < b.Path+b.Version+b.Scope
	})
	var b strings.Builder
	b.WriteString("# Third-party notices\n\nGenerated by `go run ./cmd/notices`; exact selected application module graph plus the pinned Windows resource tool graph. Public upstream attribution contacts are retained as license text. These components are not owned by phohoccode.\n\n")
	b.WriteString("MIT: retain the supplied copyright/permission texts in copies or substantial portions. BSD: retain notices/conditions/disclaimers in source and binary documentation; respect any non-endorsement clause. Apache-2.0: preserve the license, applicable notices and attribution; identify modifications when made and respect patent/trademark terms. Full upstream texts below control. No third-party source was modified in this branding change.\n\n")
	b.WriteString("The proposed project license must exclude these third-party grants. Permissive licenses are not evidence of ownership of original GravityQuota contributions. Compatibility remains subject to review of the final proprietary terms.\n\n")
	b.WriteString("**Known gap:** github.com/mattn/go-localereader v0.0.1 includes MIT/author evidence in README but no full LICENSE. Its README is preserved; obtain the complete applicable notice from upstream before claiming complete redistribution compliance. No copyright year or missing text is invented.\n\n")
	b.WriteString("Assets: Catppuccin Go palette is included below. No font files or custom application icon are bundled. Existing dashboard screenshot provenance has not been independently established. Google Antigravity is separately installed, not redistributed in this artifact.\n\n")
	b.WriteString("| Module | Version | Scope | License identification from supplied text | Attribution evidence |\n|---|---|---|---|---|\n")
	for _, r := range records {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", r.Path, r.Version, r.Scope, classification(r.Texts), copyrightOwner(r.Texts))
	}
	for _, r := range records {
		fmt.Fprintf(&b, "\n## %s %s\n\n%s\n", r.Path, r.Version, r.Scope)
		names := []string{}
		for name := range r.Texts {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			fmt.Fprintf(&b, "\n### %s\n\n````text\n%s\n````\n", name, strings.TrimRight(r.Texts[name], "\n"))
		}
	}
	root, err := command(*goPath, "", "env", "GOROOT")
	if err != nil {
		return err
	}
	goVersion, err := command(*goPath, "", "version")
	if err != nil {
		return err
	}
	fmt.Fprintf(&b, "\n## Go toolchain / standard library\n\n%s\n", strings.TrimSpace(string(goVersion)))
	standard, err := texts(strings.TrimSpace(string(root)))
	if err != nil {
		return err
	}
	names := []string{}
	for name := range standard {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Fprintf(&b, "\n### %s\n\n````text\n%s\n````\n", name, standard[name])
	}
	return os.WriteFile(*out, []byte(b.String()), 0644)
}
