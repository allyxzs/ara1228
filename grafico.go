package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders saved minutes per task (automation queue order),
// deterministic byte-for-byte.
func ChartSVG(tasks []Task, shiftMinutes float64) string {
	s, err := Simulate(tasks, shiftMinutes)
	if err != nil {
		s = Summary{}
	}
	maxSaved := 1.0
	for _, r := range s.Queue {
		if r.SavedMinutes > maxSaved {
			maxSaved = r.SavedMinutes
		}
	}
	colors := map[string]string{"automate_now": "#2dd4bf", "pilot": "#facc15", "keep_manual": "#64748b"}
	h := 120 + len(s.Queue)*58
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 920 %d" role="img" aria-label="Minutes saved per shift by task">`+"\n", h))
	b.WriteString(fmt.Sprintf(`<rect width="920" height="%d" fill="#03201e"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#e6fff9">ARA 1228 — Minutes saved per shift by task</text>`+"\n", h))
	b.WriteString(fmt.Sprintf(`<text x="40" y="74" font-family="monospace" font-size="14" fill="#5eead4">total saved %.0f min (%.2f h) · %.1f%% of manual time · teal = automate now, yellow = pilot</text>`+"\n", s.SavedMinutes, s.SavedHours, s.SavingsPct))
	for i, r := range s.Queue {
		y := 96 + i*58
		w := r.SavedMinutes / maxSaved * 420
		if w < 0 {
			w = 0
		}
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="15" fill="#c9f5ec">#%d %s</text>`, y+22, r.QueuePosition, r.Name))
		b.WriteString(fmt.Sprintf(`<rect x="370" y="%d" width="%.1f" height="32" rx="9" fill="%s"/>`, y, w, colors[r.Recommendation]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%.0f min</text>`+"\n", 382+w, y+22, r.SavedMinutes))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
