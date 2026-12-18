package main

import (
	"fmt"
	"strings"
)

// GraficoSVG renders the deterministic demo chart (byte-for-byte stable).
func GraficoSVG() string {
	labels, values := DemoSeries()
	mx := 0.0
	for _, v := range values {
		if v > mx {
			mx = v
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 700 300"><rect width="700" height="300" fill="#04140a"/>`)
	fmt.Fprintf(&b, `<text x="34" y="38" font-family="sans-serif" font-size="19" font-weight="bold" fill="#f4f6f8">Load per block (AU)</text>`)
	step := 560 / len(values)
	for i, v := range values {
		h := 190 * v / mx
		x := 70 + i*step
		w := step - 18
		if w > 84 {
			w = 84
		}
		fill := "#4ade80"
		if i%2 == 1 {
			fill = "#38bdf8"
		}
		fmt.Fprintf(&b, `<rect x="%d" y="%.1f" width="%d" height="%.1f" rx="8" fill="%s"/>`, x, 250-h, w, h, fill)
		fmt.Fprintf(&b, `<text x="%d" y="%.0f" text-anchor="middle" font-size="15" fill="#eef4f7">%g</text>`, x+w/2, 242-h, v)
		fmt.Fprintf(&b, `<text x="%d" y="274" text-anchor="middle" font-size="13" fill="#b9c6cf">%s</text>`, x+w/2, labels[i])
	}
	b.WriteString("</svg>\n")
	return b.String()
}
