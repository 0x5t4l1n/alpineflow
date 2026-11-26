// Package forest draws hills, tree lines, individual trees, the meadow,
// grass, ferns and wildflowers.
package forest

import (
	"math"

	"github.com/alpineflow/alpineflow/internal/svg"
)

// pine defines one conifer symbol. snow is 0 (bare green) to 1 (heavily frosted).
func pine(doc *svg.Doc, rng *svg.RNG, snow float64) string {
	id := doc.ID("pn")
	tiers := 11 + rng.Int(4)
	height := 150.0
	dark := svg.Mix("#1b4a2a", "#1f3f45", snow)
	mid := svg.Mix("#2f7d3a", "#2f5f62", snow)
	_, fill := doc.LinearGrad("pf", 0, -height, 0, 0, true, svg.Stops(0.0, mid, 1.0, 1.0, dark, 1.0))
	_, snowFill := doc.LinearGrad("ps", 0, -height, 0, 0, true, svg.Stops(0.0, "#ffffff", 1.0, 1.0, "#cddff2", 1.0))
	var body, light, shade, cap []string
	for i := 0; i < tiers; i++ {
		t := float64(i) / float64(tiers-1)
		yt := -height + t*(height-24)
		th := 22 + t*14
		w := 6 + 33*math.Pow(t, 0.85) + rng.R(-2, 2)
		if i == 0 {
			w = 5
		}
		yb := yt + th
		lj := rng.R(-3, 3)
		rj := rng.R(-3, 3)
		d := "M0 " + svg.F(yt) +
			"C" + svg.N(-w*0.12, yt+th*0.4, -w*0.7, yb-th*0.3, -w+lj, yb) +
			"Q" + svg.N(-w*0.66, yb+7, -w*0.33, yb-1) +
			"Q" + svg.N(0, yb+8, w*0.33, yb-1) +
			"Q" + svg.N(w*0.66, yb+7, w+rj, yb) +
			"C" + svg.N(w*0.7, yb-th*0.3, w*0.12, yt+th*0.4, 0, yt) + "Z"
		body = append(body, d)
		// sunlit right flank
		light = append(light, "M0 "+svg.F(yt)+"C"+svg.N(w*0.12, yt+th*0.4, w*0.7, yb-th*0.3, w+rj, yb)+"Q"+svg.N(w*0.5, yb+2, w*0.2, yb-th*0.4)+"Z")
		// shadow underside
		shade = append(shade, "M"+svg.N(-w+lj, yb)+"Q"+svg.N(-w*0.66, yb+7, -w*0.33, yb-1)+"Q"+svg.N(0, yb+8, w*0.33, yb-1)+"Q"+svg.N(w*0.66, yb+7, w+rj, yb)+"L"+svg.N(w*0.8, yb-th*0.2)+"Q"+svg.N(0, yb+th*0.05, -w*0.8, yb-th*0.2)+"Z")
		if snow > 0.05 {
			cover := 0.3 + 0.35*snow
			sw := w * (0.45 + 0.3*snow)
			sb := yt + th*cover
			cap = append(cap, "M0 "+svg.F(yt-1)+
				"C"+svg.N(sw*0.15, yt+th*0.15, sw*0.8, sb-th*0.25, sw, sb)+
				"Q"+svg.N(sw*0.6, sb+5, sw*0.3, sb-2)+"Q"+svg.N(0, sb+6, -sw*0.3, sb-2)+
				"Q"+svg.N(-sw*0.6, sb+5, -sw, sb)+
				"C"+svg.N(-sw*0.8, sb-th*0.25, -sw*0.15, yt+th*0.15, 0, yt-1)+"Z")
		}
	}
	kids := []string{
		svg.E("ellipse", svg.A("cx", "2", "cy", "1", "rx", "40", "ry", "6", "fill", "#0c1f18", "opacity", "0.28")),
		svg.E("rect", svg.A("x", "-4", "y", "-30", "width", "8", "height", "31", "fill", "#4a3426")),
		svg.Path(join(body), "fill", fill),
		svg.Path(join(shade), "fill", "#0b2a1c", "opacity", "0.3"),
		svg.Path(join(light), "fill", svg.Mix("#9bd65a", "#cfe8ff", snow), "opacity", "0.28"),
	}
	if len(cap) > 0 {
		kids = append(kids, svg.Path(join(cap), "fill", snowFill))
	}
	doc.Def(svg.E("g", svg.A("id", id), kids...))
	return id
}

func join(ds []string) string {
	s := ""
	for _, d := range ds {
		s += d
	}
	return s
}

// blob returns a closed organic shape built from midpoint-smoothed quadratics.
func blob(rng *svg.RNG, cx, cy, r float64, n int) string {
	pts := make([]svg.Pt, n)
	for i := range pts {
		a := 2 * math.Pi * float64(i) / float64(n)
		k := r * rng.R(0.8, 1.15)
		pts[i] = svg.Pt{X: cx + math.Cos(a)*k, Y: cy + math.Sin(a)*k*0.86}
	}
	mid := func(a, b svg.Pt) svg.Pt { return svg.Pt{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2} }
	m0 := mid(pts[n-1], pts[0])
	d := "M" + svg.I(m0.X) + " " + svg.I(m0.Y)
	for i := 0; i < n; i++ {
		m := mid(pts[i], pts[(i+1)%n])
		d += "Q" + svg.I(pts[i].X) + " " + svg.I(pts[i].Y) + " " + svg.I(m.X) + " " + svg.I(m.Y)
	}
	return d + "Z"
}

// broadleaf defines a deciduous tree with trunk, limbs and a layered canopy.
func broadleaf(doc *svg.Doc, rng *svg.RNG, hue int) string {
	id := doc.ID("bl")
	palettes := [][4]string{
		{"#1b5a2c", "#2f8a3a", "#6cc04a", "#c9ee6e"},
		{"#245c2a", "#3d9140", "#86c94c", "#e0f27a"},
		{"#17503a", "#2a8052", "#5fb865", "#b7e87c"},
		{"#3b6a22", "#69a62f", "#aed44a", "#f0f58a"},
	}
	pal := palettes[hue%len(palettes)]
	trunk := "M-7 0C-6 -20 -5 -40 -3 -66L3 -66C5 -40 6 -20 8 0Z"
	limbs := "M-2 -50C-16 -62 -26 -72 -36 -92M2 -52C14 -66 24 -76 34 -94M0 -60C-2 -76 0 -90 -4 -104"
	var dk, md, lt, hl []string
	nb := 13
	for i := 0; i < nb; i++ {
		a := rng.R(0, 2*math.Pi)
		rr := rng.R(0.15, 1) * 40
		cx, cy := math.Cos(a)*rr*1.25, -96+math.Sin(a)*rr*0.8
		r := rng.R(18, 28)
		dk = append(dk, blob(rng, cx, cy, r, 7))
		md = append(md, blob(rng, cx+3, cy-4, r*0.8, 7))
		lt = append(lt, blob(rng, cx+7, cy-9, r*0.52, 6))
		hl = append(hl, blob(rng, cx+10+rng.R(-6, 6), cy-13+rng.R(-4, 4), r*0.22, 5))
	}
	doc.Def(svg.E("g", svg.A("id", id),
		svg.E("ellipse", svg.A("cx", "4", "cy", "1", "rx", "52", "ry", "7", "fill", "#0c1f18", "opacity", "0.28")),
		svg.Path(trunk, "fill", "#5a3d2b"),
		svg.Path("M2 0C3 -20 3 -40 2 -66L3 -66C5 -40 6 -20 8 0Z", "fill", "#7a5a3a", "opacity", "0.55"),
		svg.Path(limbs, "fill", "none", "stroke", "#4e3524", "stroke-width", "5", "stroke-linecap", "round"),
		svg.Path(join(dk), "fill", pal[0], "stroke", "#0c3018", "stroke-opacity", "0.35", "stroke-width", "3"),
		svg.Path(join(md), "fill", pal[1]),
		svg.Path(join(lt), "fill", pal[2], "opacity", "0.95"),
		svg.Path(join(hl), "fill", pal[3], "opacity", "0.55"),
	))
	return id
}
