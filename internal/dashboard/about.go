package dashboard

import (
	"gravityquota/internal/buildinfo"
	"strings"
)

func (m manager) aboutLines() []string {
	info := buildinfo.Current()
	t := m.palette()
	disclaimer := strings.SplitN(buildinfo.Independence, ". ", 2)
	return []string{
		t.strong.Render(info.ProductName), t.muted.Render("Independent Antigravity Quota Monitor"), "",
		"Version: " + info.Version, "Developer: " + info.Developer,
		"Copyright: " + buildinfo.CopyrightNotice(t.ascii), "License: " + info.License,
		"Build: " + info.BuildChannel, "Commit: " + info.GitCommit,
		"Platform: " + info.TargetOS + "/" + info.TargetArchitecture, "Built: " + info.BuildDate, "",
		"Local-first. Privacy-focused. Lightweight.", "",
		disclaimer[0] + ".", disclaimer[1],
	}
}
