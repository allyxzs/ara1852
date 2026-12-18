package main

import (
	"fmt"
	"math"
	"strings"
)

func chartSVG(res Result) string {
	mx := 1.0
	for _, r := range res.Rows {
		if math.Abs(r.Value) > mx {
			mx = math.Abs(r.Value)
		}
	}
	var b strings.Builder
	h := 100 + len(res.Rows)*52
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="920" height="%d" viewBox="0 0 920 %d">`, h, h)
	fmt.Fprintf(&b, `<rect width="920" height="%d" fill="#0a1420"/>`, h)
	fmt.Fprintf(&b, `<text x="24" y="40" fill="#ffffff" font-family="sans-serif" font-size="21" font-weight="bold">ARA 1852 — Kilometres per leg</text>`)
	for i, r := range res.Rows {
		y := 70 + i*52
		bw := int(560 * math.Abs(r.Value) / mx)
		fmt.Fprintf(&b, `<text x="24" y="%d" fill="#dbeafe" font-family="sans-serif" font-size="15">%s</text>`, y+20, r.Label)
		fmt.Fprintf(&b, `<rect x="250" y="%d" width="%d" height="30" rx="9" fill="#f97316"/>`, y, bw)
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="#e8f1f8" font-family="sans-serif" font-size="15">%v</text>`, 262+bw, y+21, r.Value)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
