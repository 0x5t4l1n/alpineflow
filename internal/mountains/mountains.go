// Package mountains builds the layered alpine ranges: fractal ridgelines,
// snow caps with gullies, lit and shadowed flanks and atmospheric haze.
package mountains

import (
	"math"

	"github.com/alpineflow/alpineflow/internal/svg"
)

type layerSpec struct {
	base, hmax, spacing float64
	rockTop, rockBot    string
	haze                float64 // opacity of the foot haze
}

var specs = []layerSpec{
	{base: 520, hmax: 440, spacing: 520, rockTop: "#8aa0c4", rockBot: "#cbd9ec", haze: 0.9},
	{base: 560, hmax: 330, spacing: 400, rockTop: "#6c86ab", rockBot: "#b0c2da", haze: 0.85},
	{base: 600, hmax: 240, spacing: 310, rockTop: "#506c8e", rockBot: "#90a9c3", haze: 0.7},
	{base: 645, hmax: 150, spacing: 250, rockTop: "#3a5576", rockBot: "#6f8ca7", haze: 0.55},
}

const step = 5.0

// Layers returns one SVG group per range, from the farthest to the nearest.
func Layers(doc *svg.Doc, env *svg.Env) []string {
	var out []string
	for i := range specs {
		out = append(out, layer(doc, env, i))
	}
	return out
}

type peak struct{ x, h, w, e float64 }

func layer(doc *svg.Doc, env *svg.Env, li int) string {
	sp := specs[li]
	rng := env.RNG("mountains" + string(rune('a'+li)))
	noise := env.Noise("mtn" + string(rune('a'+li)))
	vw := env.VW
	dens := svg.Clamp(env.Mountain, 0.3, 2.5)
	hmax := sp.hmax * (0.9 + 0.1*svg.Clamp(dens, 0.5, 1.5))

	// Peak list.
	n := int(math.Round(vw / (sp.spacing / dens)))
	if n < 3 {
		n = 3
	}
	var peaks []peak
	for i := 0; i < n; i++ {
		x := (float64(i)+0.5)*vw/float64(n) + rng.R(-0.35, 0.35)*vw/float64(n)
		h := hmax * rng.R(0.55, 1.0)
		if rng.F() < 0.35 {
			h = hmax * rng.R(0.9, 1.0)
		}
		peaks = append(peaks, peak{x: x, h: h, w: sp.spacing * rng.R(0.75, 1.35) / dens * 1.1, e: rng.R(1.1, 1.6)})
	}
	// Two extra mighty summits on the far range.
	if li == 0 {
		peaks = append(peaks, peak{x: vw * 0.22, h: hmax * 1.0, w: vw * 0.2, e: 1.25}, peak{x: vw * 0.8, h: hmax * 0.97, w: vw * 0.19, e: 1.3})
	}

	cnt := int(vw/step) + 3
	H := make([]float64, cnt)
	X := make([]float64, cnt)
	for i := range H {
		x := float64(i)*step - step
		X[i] = x
		h := 0.0
		for _, p := range peaks {
			u := math.Abs(x-p.x) / p.w
			if u < 1 {
				v := p.h * math.Pow(1-u, p.e)
				if v > h {
					h = v
				}
			}
		}
		h = math.Max(h, hmax*0.16*(0.4+noise.FBM(x/260, 3)))
		rel := svg.Clamp(h/hmax, 0, 1)
		h *= 1 + (noise.FBM(x/55, 3)-0.5)*0.18
		h += (noise.Ridged(x/38+40, 3) - 0.32) * 0.2 * hmax * svg.Smoothstep(0.15, 0.7, rel)
		h += (noise.At(x/9) - 0.5) * 5 * rel
		valley := math.Exp(-math.Pow((x-env.Cx)/(0.085*vw), 2))
		if li == 0 {
			h *= 1 - 0.22*valley
		} else {
			h *= 1 - 0.62*valley
		}
		H[i] = math.Max(h, 4)
	}
	ridgeY := func(i int) float64 { return sp.base - H[i] }

	// Ridge outline path.
	var ridge []svg.Pt
	for i := range H {
		ridge = append(ridge, svg.Pt{X: X[i], Y: ridgeY(i)})
	}
	shapeD := svg.Poly(ridge, false, svg.I) + "L" + svg.I(X[cnt-1]) + " " + svg.I(sp.base+40) + "L" + svg.I(X[0]) + " " + svg.I(sp.base+40) + "Z"
	shapeID := doc.ID("mt")
	doc.Def(svg.E("path", svg.A("id", shapeID, "d", shapeD)))
	clipID := doc.ID("mc")
	doc.Def(svg.E("clipPath", svg.A("id", clipID), svg.Use(shapeID, "")))

	top := sp.base - hmax*1.05
	_, rockFill := doc.LinearGrad("mr", 0, top, 0, sp.base, true, svg.Stops(0.0, sp.rockTop, 1.0, 1.0, svg.Mix(sp.rockTop, sp.rockBot, 0.6), 1.0))
	_, shadeFill := doc.LinearGrad("ms", 0, top, 0, sp.base, true, svg.Stops(0.0, "#14264a", 0.5, 0.55, "#2a4570", 0.14, 1.0, "#3a5a85", 0.0))
	_, litFill := doc.LinearGrad("ml", 0, top, 0, sp.base, true, svg.Stops(0.0, "#fff3d0", 0.42, 0.8, "#ffe7b0", 0.06, 1.0, "#ffe7b0", 0.0))
	_, snowFill := doc.LinearGrad("mn", 0, top, 0, sp.base, true, svg.Stops(0.0, "#ffffff", 1.0, 1.0, "#d3e3f6", 1.0))
	_, hazeFill := doc.LinearGrad("mh", 0, sp.base-hmax*0.55, 0, sp.base+10, true, svg.Stops(0.0, "#cfe0f2", 0.0, 1.0, "#d6e4f3", sp.haze))
	_, warmFill := doc.LinearGrad("mw", 0, 0, vw, 0, true, svg.Stops(0.0, "#ffe2a0", 0.0, 0.45, "#ffe2a0", 0.0, 1.0, "#ffcf70", 0.34))
	_, greenFill := doc.LinearGrad("mg", 0, sp.base-hmax*0.62, 0, sp.base, true, svg.Stops(0.0, "#5c9a4a", 0.0, 0.55, "#4d8a3f", 0.35, 1.0, "#2f6a35", 0.82))
	_, frostFill := doc.LinearGrad("mf", 0, sp.base-hmax*0.7, 0, sp.base, true, svg.Stops(0.0, "#ffffff", 0.0, 1.0, "#eaf3ff", 0.7))
	rightMask := doc.HMask(true, 0.3, 0.7)
	leftMask := doc.HMask(false, 0.3, 0.7)

	var sb []string
	sb = append(sb, svg.Use(shapeID, svg.A("fill", rockFill)))

	// Peak detection for shading.
	type apex struct{ a, vl, vr int }
	var apexes []apex
	win := 16
	for i := win; i < cnt-win; i++ {
		if H[i] < hmax*0.4 {
			continue
		}
		isMax := true
		for k := i - win; k <= i+win; k++ {
			if H[k] > H[i] {
				isMax = false
				break
			}
		}
		if !isMax {
			continue
		}
		vl := i
		for vl > 1 && vl > i-70 && H[vl-1] <= H[vl] {
			vl--
		}
		vr := i
		for vr < cnt-2 && vr < i+70 && H[vr+1] <= H[vr] {
			vr++
		}
		apexes = append(apexes, apex{i, vl, vr})
	}

	var lit, shade, creaseDark, creaseLight []string
	yb := sp.base + 4
	for _, ap := range apexes {
		xa, ya := X[ap.a], ridgeY(ap.a)
		drift := rng.R(0.08, 0.5)
		spur := func() []svg.Pt {
			var pts []svg.Pt
			steps := 9
			for k := 0; k <= steps; k++ {
				t := float64(k) / float64(steps)
				pts = append(pts, svg.Pt{X: xa + drift*(yb-ya)*t + rng.R(-9, 9)*t*(1-t)*4, Y: ya + (yb-ya)*t})
			}
			return pts
		}
		sp1 := spur()
		// Shadow (west) flank
		var pts []svg.Pt
		for i := ap.vl; i <= ap.a; i++ {
			pts = append(pts, svg.Pt{X: X[i], Y: ridgeY(i)})
		}
		pts = append(pts, sp1[1:]...)
		pts = append(pts, svg.Pt{X: X[ap.vl], Y: yb})
		shade = append(shade, svg.Poly(pts, true, svg.I))
		// Lit (east) flank
		pts = nil
		for i := ap.a; i <= ap.vr; i++ {
			pts = append(pts, svg.Pt{X: X[i], Y: ridgeY(i)})
		}
		pts = append(pts, svg.Pt{X: X[ap.vr], Y: yb})
		for k := len(sp1) - 1; k >= 1; k-- {
			pts = append(pts, sp1[k])
		}
		lit = append(lit, svg.Poly(pts, true, svg.I))
		// Gullies
		for g := 0; g < 5; g++ {
			west := g%2 == 0
			var si int
			if west {
				si = ap.a - 3 - rng.Int(max(1, ap.a-ap.vl-3))
			} else {
				si = ap.a + 3 + rng.Int(max(1, ap.vr-ap.a-3))
			}
			if si < 0 || si >= cnt {
				continue
			}
			x0, y0 := X[si], ridgeY(si)
			length := (yb - y0) * rng.R(0.25, 0.75)
			var line []svg.Pt
			dx := rng.R(-0.35, 0.35)
			if west {
				dx -= 0.1
			} else {
				dx += 0.1
			}
			for k := 0; k <= 6; k++ {
				t := float64(k) / 6
				line = append(line, svg.Pt{X: x0 + dx*length*t + rng.R(-5, 5)*t, Y: y0 + length*t})
			}
			d := svg.Poly(line, false, svg.I)
			if west {
				creaseDark = append(creaseDark, d)
			} else {
				creaseLight = append(creaseLight, d)
			}
		}
	}
	for _, d := range lit {
		sb = append(sb, svg.Path(d, "fill", litFill))
	}

	// Snow cover.
	kl := svg.Clamp(0.34+0.07*float64(li)-0.1*(env.Snow-1), 0.1, 0.9)
	kr := svg.Clamp(0.7+0.06*float64(li)-0.03*(env.Snow-1), 0.2, 0.95)
	var snowSub []string
	var upper, lower []svg.Pt
	flush := func() {
		if len(upper) > 2 {
			pts := append([]svg.Pt{}, upper...)
			for k := len(lower) - 1; k >= 0; k-- {
				pts = append(pts, lower[k])
			}
			snowSub = append(snowSub, svg.Poly(pts, true, svg.I))
		}
		upper, lower = nil, nil
	}
	for i := range H {
		x := X[i]
		k := svg.Lerp(kl, kr, env.Warm(x))
		jag := (noise.Ridged(x/34+90, 3)-0.38)*0.34*hmax + (noise.At(x/7)-0.5)*9
		level := hmax*k + jag
		if H[i] > level {
			upper = append(upper, svg.Pt{X: x, Y: ridgeY(i)})
			lower = append(lower, svg.Pt{X: x, Y: sp.base - level})
		} else {
			flush()
		}
	}
	flush()
	for _, d := range snowSub {
		sb = append(sb, svg.Path(d, "fill", snowFill))
	}
	// Frost on lower west slopes.
	sb = append(sb, svg.E("rect", svg.A("x", "0", "y", svg.I(top), "width", svg.I(vw), "height", svg.I(sp.base+40-top), "fill", frostFill, "clip-path", "url(#"+clipID+")", "mask", leftMask)))
	for _, d := range shade {
		sb = append(sb, svg.Path(d, "fill", shadeFill))
	}
	sb = append(sb, svg.Path(join(creaseDark), "fill", "none", "stroke", "#10213f", "stroke-opacity", "0.22", "stroke-width", "1.6", "stroke-linejoin", "round"))
	sb = append(sb, svg.Path(join(creaseLight), "fill", "none", "stroke", "#fff6dc", "stroke-opacity", "0.3", "stroke-width", "1.3", "stroke-linejoin", "round"))
	// Warm sun on the east, green foothills, haze.
	clip := "url(#" + clipID + ")"
	full := svg.A("x", "0", "y", svg.I(top), "width", svg.I(vw), "height", svg.I(sp.base+40-top))
	sb = append(sb, svg.E("rect", full+svg.A("fill", warmFill, "clip-path", clip)))
	if li >= 1 {
		sb = append(sb, svg.E("rect", full+svg.A("fill", greenFill, "clip-path", clip, "mask", rightMask)))
	}
	sb = append(sb, svg.E("rect", full+svg.A("fill", hazeFill, "clip-path", clip)))
	return svg.G("", sb...)
}

func join(ds []string) string {
	s := ""
	for _, d := range ds {
		s += d
	}
	return s
}
