package forest

import (
	"math"

	"github.com/alpineflow/alpineflow/internal/svg"
)

// GroundTop is the y of the meadow's far edge at x.
func GroundTop(env *svg.Env, x float64) float64 {
	n := env.Noise("ground")
	v := math.Exp(-math.Pow((x-env.Cx)/(0.08*env.VW), 2))
	return 706 + (n.FBM(x/260, 3)-0.5)*44 + 6*v
}

type hillSpec struct {
	base, amp, tree float64
	west, mid, east string
	tWest, tEast    string
}

var hillSpecs = []hillSpec{
	{base: 606, amp: 34, tree: 26, west: "#e3edf8", mid: "#b7d0c8", east: "#6fa356", tWest: "#546d86", tEast: "#2b6a34"},
	{base: 652, amp: 30, tree: 34, west: "#dbe8f5", mid: "#9dc09b", east: "#5b9b44", tWest: "#3f5a70", tEast: "#1f5a2c"},
	{base: 690, amp: 22, tree: 40, west: "#e6f0fa", mid: "#a8c99a", east: "#66a64a", tWest: "#34506a", tEast: "#18502a"},
}

// Hills returns the rolling hills with their pine and broadleaf tree lines,
// from far to near.
func Hills(doc *svg.Doc, env *svg.Env) []string {
	var out []string
	for li, hs := range hillSpecs {
		rng := env.RNG("hills" + string(rune('a'+li)))
		n := env.Noise("hill" + string(rune('a'+li)))
		dens := svg.Clamp(env.Forest, 0.2, 2.2)
		ridge := func(x float64) float64 {
			v := math.Exp(-math.Pow((x-env.Cx)/(0.07*env.VW), 2))
			return hs.base - (n.FBM(x/210, 4)-0.5)*hs.amp*2 + 14*v
		}
		var hp []svg.Pt
		for x := -20.0; x <= env.VW+20; x += 16 {
			hp = append(hp, svg.Pt{X: x, Y: ridge(x)})
		}
		d := svg.Smooth(hp, false) + "L" + svg.F(env.VW+20) + " " + svg.F(hs.base+170) + "L-20 " + svg.F(hs.base+170) + "Z"
		_, hf := doc.LinearGrad("hh", 0, 0, env.VW, 0, true, svg.Stops(0.0, hs.west, 1.0, 0.36, hs.west, 1.0, 0.56, hs.mid, 1.0, 0.8, hs.east, 1.0, 1.0, hs.east, 1.0))
		_, hv := doc.LinearGrad("hv", 0, hs.base-hs.amp, 0, hs.base+120, true, svg.Stops(0.0, "#ffffff", 0.0, 1.0, "#1e4a3a", 0.3))
		kids := []string{svg.Path(d, "fill", hf), svg.Path(d, "fill", hv)}

		// Tree line: spire pines in the west, rounded crowns in the east.
		_, tf := doc.LinearGrad("ht", 0, 0, env.VW, 0, true, svg.Stops(0.0, hs.tWest, 1.0, 0.4, hs.tWest, 1.0, 0.62, svg.Mix(hs.tWest, hs.tEast, 0.6), 1.0, 0.8, hs.tEast, 1.0, 1.0, hs.tEast, 1.0))
		var sb []string
		sb = append(sb, "M-20 "+svg.I(ridge(-20)+6))
		stepx := 9.0 / dens
		if stepx < 3 {
			stepx = 3
		}
		for x := -20.0; x < env.VW+20; x += stepx * rng.R(0.8, 1.3) {
			ry := ridge(x) + 3
			w := rng.R(0.8, 1.4) * stepx * 1.4
			h := hs.tree * rng.R(0.45, 1.1) * (0.8 + 0.4*n.At(x/40))
			warm := env.Warm(x)
			if rng.F() < warm*0.7 {
				// rounded crown
				sb = append(sb, "L"+iN(x, ry)+"Q"+iN(x-w*0.6, ry-h*0.9, x+w*0.3, ry-h*0.85)+"Q"+iN(x+w*1.1, ry-h*0.7, x+w, ry))
			} else {
				sb = append(sb, "L"+iN(x, ry)+"L"+iN(x+w*0.18, ry-h*0.45)+"L"+iN(x+w*0.05, ry-h*0.42)+"L"+iN(x+w*0.5, ry-h)+"L"+iN(x+w*0.72, ry-h*0.42)+"L"+iN(x+w*0.82, ry-h*0.44)+"L"+iN(x+w, ry))
			}
		}
		sb = append(sb, "L"+iN(env.VW+20, ridge(env.VW+20)+60)+"L-20 "+svg.I(ridge(-20)+60)+"Z")
		td := join(sb)
		tid := doc.ID("tl")
		doc.Def(svg.E("path", svg.A("id", tid, "d", td)))
		kids = append(kids, svg.Use(tid, svg.A("fill", tf)))
		// frost on the western tree tops
		out = append(out, svg.G("", kids...))
	}
	return out
}

// Meadow paints the ground, snow in the west fading into lush grass in the east.
func Meadow(doc *svg.Doc, env *svg.Env) string {
	var pts []svg.Pt
	for x := -20.0; x <= env.VW+20; x += 20 {
		pts = append(pts, svg.Pt{X: x, Y: GroundTop(env, x)})
	}
	d := svg.Smooth(pts, false) + "L" + svg.F(env.VW+20) + " 1100L-20 1100Z"
	_, grass := doc.LinearGrad("gm", 0, 690, 0, 1080, true, svg.Stops(0.0, "#9ccb58", 1.0, 0.35, "#6fae44", 1.0, 1.0, "#2f6a30", 1.0))
	_, snow := doc.LinearGrad("gs", 0, 690, 0, 1080, true, svg.Stops(0.0, "#eef5fc", 1.0, 0.5, "#dce9f6", 1.0, 1.0, "#bcd2e8", 1.0))
	_, warmLight := doc.LinearGrad("gw", 0, 0, env.VW, 0, true, svg.Stops(0.0, "#ffe9a0", 0.0, 0.5, "#ffe9a0", 0.0, 1.0, "#ffd86a", 0.3))
	west := doc.HMask(false, 0.3, 0.68)
	out := []string{
		svg.Path(d, "fill", grass),
		svg.Path(d, "fill", warmLight),
		svg.Path(d, "fill", snow, "mask", west),
	}
	// soft drifts of snow and blue shadows
	rng := env.RNG("drifts")
	var drifts []string
	for i := 0; i < 26; i++ {
		x := rng.R(-40, env.VW*0.62)
		y := rng.R(730, 1070)
		s := 0.4 + (y-700)/380
		rx, ry := rng.R(70, 190)*s, rng.R(8, 18)*s
		col := "#ffffff"
		op := 0.55
		if i%2 == 0 {
			col, op = "#a9c3e0", 0.3
		}
		drifts = append(drifts, svg.E("ellipse", svg.A("cx", svg.F(x), "cy", svg.F(y), "rx", svg.F(rx), "ry", svg.F(ry), "fill", col, "opacity", svg.F(op))))
	}
	out = append(out, svg.G(svg.A("mask", west), drifts...))
	// sunlit patches in the east
	g := doc.RadialGrad("gq", svg.Stops(0.0, "#fff1a8", 0.5, 1.0, "#fff1a8", 0.0))
	for i := 0; i < 12; i++ {
		x := rng.R(env.VW*0.5, env.VW)
		y := rng.R(740, 1060)
		s := 0.5 + (y-700)/380
		out = append(out, svg.E("ellipse", svg.A("cx", svg.F(x), "cy", svg.F(y), "rx", svg.F(rng.R(90, 200)*s), "ry", svg.F(rng.R(12, 26)*s), "fill", g)))
	}
	return svg.G("", out...)
}

func iN(vs ...float64) string {
	out := ""
	for i, v := range vs {
		if i > 0 {
			out += " "
		}
		out += svg.I(v)
	}
	return out
}
