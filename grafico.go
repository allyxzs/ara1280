package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders duration vs agenda minutes per meeting (deterministic).
func ChartSVG(s Summary) string {
	const w, h, left, top, rowH = 920, 420, 210, 64, 48
	maxMin := 1
	for _, m := range s.Meetings {
		if m.DurationMin > maxMin {
			maxMin = m.DurationMin
		}
		if m.AgendaMin > maxMin {
			maxMin = m.AgendaMin
		}
	}
	scale := float64(w-left-90) / float64(maxMin)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", w, h, w, h)
	b.WriteString(`<rect width="100%" height="100%" fill="#071a33"/>` + "\n")
	b.WriteString(`<text x="32" y="38" fill="#eaf2ff" font-family="sans-serif" font-size="22" font-weight="bold">ARA 1280 — Meeting Manager</text>` + "\n")
	b.WriteString(`<text x="32" y="58" fill="#9db8d9" font-family="sans-serif" font-size="13">Duration (navy bar) vs agenda minutes (cyan) · demo week, reference 2026-12-17</text>` + "\n")
	for i, m := range s.Meetings {
		y := top + i*rowH
		dw := float64(m.DurationMin) * scale
		aw := float64(m.AgendaMin) * scale
		fmt.Fprintf(&b, `<text x="32" y="%d" fill="#cfe0f5" font-family="sans-serif" font-size="13">%s</text>`+"\n", y+16, esc(m.Title))
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%.1f" height="18" rx="6" fill="#2b5ea7"/>`+"\n", left, y, dw)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%.1f" height="8" rx="4" fill="#38e1ff"/>`+"\n", left, y+5, aw)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" fill="#eaf2ff" font-family="sans-serif" font-size="12">%d min · %.0f%% agenda · %.2f</text>`+"\n",
			float64(left)+dw+10, y+15, m.DurationMin, m.CoveragePct, m.Cost)
	}
	fmt.Fprintf(&b, `<text x="32" y="%d" fill="#9db8d9" font-family="sans-serif" font-size="13">Weekly %.2f h · person-hours %.2f · estimated cost %.2f · coverage %.1f%% · %d overdue actions</text>`+"\n",
		h-18, s.WeeklyHours, s.PersonHours, s.EstimatedCost, s.CoveragePct, s.ActionsOverdue)
	b.WriteString("</svg>\n")
	return b.String()
}

func esc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}
