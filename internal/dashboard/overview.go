package dashboard

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/bubbles/table"

	"gravityquota/internal/profiles"
)

func (m manager) overviewView(t theme, body area) []string {
	width := min(body.width, 94)
	available := max(1, body.height-5)
	start := min(m.overviewOffset, max(0, len(m.rows)-available))
	end := min(start+available, len(m.rows))
	rows := make([]table.Row, 0, end-start)
	for _, row := range m.rows[start:end] {
		status, _ := statusLabel(t, row)
		auth := t.glyph("—", "-")
		if row.NeedsLogin {
			auth = "Sign in"
		} else if row.Snapshot != nil {
			auth = "Verified"
		}
		lowest := t.glyph("—", "-")
		if f, ok := lowestQuota(row); ok {
			lowest = percentage(f)
		}
		rows = append(rows, table.Row{row.Name, auth, status, lowest})
	}
	styles := table.Styles{Header: t.brand.Padding(0, 1), Cell: t.text.Padding(0, 1), Selected: t.text}
	model := table.New(
		table.WithColumns([]table.Column{{Title: "Profile", Width: max(8, width-48)},
			{Title: "Account", Width: 12}, {Title: "Quota data", Width: 12}, {Title: "Lowest", Width: 12}}),
		table.WithRows(rows), table.WithStyles(styles), table.WithHeight(available+1),
	)
	content := strings.Split(model.View(), "\n")
	content = append(content, t.muted.Render(fmt.Sprintf("%d%s%d of %d accounts", start+1, t.glyph("–", "-"), end, len(m.rows))))
	return t.frame("All accounts", content, width, body.height, true)
}

func lowestQuota(row profiles.Result) (float64, bool) {
	lowest, ok := 1.0, false
	if row.Snapshot != nil && !row.NeedsLogin {
		for _, group := range row.Snapshot.Groups {
			for _, bucket := range group.Buckets {
				if bucket.Disabled || bucket.Fraction == nil {
					continue
				}
				fraction := *bucket.Fraction
				if fraction >= 0 && fraction <= 1 && !math.IsNaN(fraction) {
					lowest, ok = min(lowest, fraction), true
				}
			}
		}
	}
	return lowest, ok
}
