package water

import (
	"math"
	"sort"

	"github.com/alpineflow/alpineflow/internal/animation"
	"github.com/alpineflow/alpineflow/internal/svg"
)

// rockSymbols defines mossy and snowy rock symbols and returns their ids.
func rockSymbols(doc *svg.Doc, rng *svg.RNG) (moss, snow []string) {
	body := doc.ID("rg")
	doc.Def(svg.E("linearGradient", svg.A("id", body, "x1", "0.2", "y1", "0", "x2", "0.8", "y2", "1"), svg.Stops(0.0, "#c3cacc", 1.0, 0.5, "#818c91", 1.0, 1.0, "#4b565c", 1.0)))
	mg := doc.ID("rm")
	doc.Def(svg.E("linearGradient", svg.A("id", mg, "x1", "0", "y1", "0", "x2", "0.3", "y2", "1"), svg.Stops(0.0, "#b4da66", 1.0, 0.6, "#68a243", 1.0, 1.0, "#3e7a37", 1.0)))
	sg := doc.ID("rn")
	doc.Def(svg.E("linearGradient", svg.A("id", sg, "x1", "0", "y1", "0", "x2", "0.3", "y2", "1"), svg.Stops(0.0, "#ffffff", 1.0, 1.0, "#cfe0f2", 1.0)))
	for v := 0; v < 8; v++ {
		bw := rng.R(46, 74)
		bh := rng.R(26, 44)
		var top []svg.Pt
		n := 9
		for j := 0; j <= n; j++ {
			a := math.Pi * (1 - float64(j)/float64(n))
			r := rng.R(0.82, 1.08)
			top = append(top, svg.Pt{X: math.Cos(a) * bw / 2 * r, Y: -math.Sin(a)*bh*r + 2})
		}
		bodyPts := append([]svg.Pt{}, top...)
		bodyPts = append(bodyPts, svg.Pt{X: bw * 0.42, Y: 3}, svg.Pt{X: -bw * 0.42, Y: 3})
		bd := svg.Smooth(bodyPts, true)
		// cap (moss or snow) follows the top outline then returns along a ragged lower edge
		cap := append([]svg.Pt{}, top...)
		for j := n; j >= 0; j-- {
			cap = append(cap, svg.Pt{X: top[j].X * rng.R(0.85, 1), Y: top[j].Y*rng.R(0.25, 0.5) - 1})
		}
		cd := svg.Smooth(cap, true)
		facet := svg.Poly([]svg.Pt{{X: -bw * 0.1, Y: -bh * 0.5}, {X: bw * 0.15, Y: 3}, {X: -bw * 0.4, Y: 3}, {X: -bw * 0.45, Y: -bh * 0.2}}, true, svg.F)
		shadow := svg.E("ellipse", svg.A("cx", "0", "cy", "3", "rx", svg.F(bw*0.62), "ry", svg.F(bh*0.16), "fill", "#0e2418", "opacity", "0.35"))
		common := []string{shadow, svg.Path(bd, "fill", "url(#"+body+")"), svg.Path(facet, "fill", "#26323a", "opacity", "0.28")}
		spots := ""
		for k := 0; k < 4; k++ {
			spots += svg.E("ellipse", svg.A("cx", svg.F(rng.R(-bw*0.3, bw*0.3)), "cy", svg.F(-bh*rng.R(0.5, 0.85)), "rx", svg.F(rng.R(3, 7)), "ry", svg.F(rng.R(1.5, 3)), "fill", "#d8f08a", "opacity", "0.55"))
		}
		mid := doc.ID("rk")
		doc.Def(svg.E("g", svg.A("id", mid), append(common, svg.Path(cd, "fill", "url(#"+mg+")"), spots)...))
		moss = append(moss, mid)
		sid := doc.ID("rk")
		doc.Def(svg.E("g", svg.A("id", sid), append(common, svg.Path(cd, "fill", "url(#"+sg+")"))...))
		snow = append(snow, sid)
	}
	return
}

// Rocks places mossy rocks on the banks and a few in the current.
func (r *River) Rocks(doc *svg.Doc) []svg.Item {
	env := r.env
	rng := env.RNG("rocks")
	moss, snow := rockSymbols(doc, rng)
	type rock struct {
		x, y, s float64
		inWater bool
	}
	var rocks []rock
	count := int(36 * math.Max(0.6, env.Forest))
	for i := 0; i < count; i++ {
		y := rng.R(620, 1075)
		s := 0.3 + (y-600)/480*1.15
		side := 1.0
		if rng.F() < 0.5 {
			side = -1
		}
		inW := rng.F() < 0.28
		var x float64
		if inW {
			x = r.X(y) + rng.R(-0.8, 0.8)*r.HW(y)
		} else {
			x = r.X(y) + side*(r.HW(y)+rng.R(-4, 40)*s)
		}
		rocks = append(rocks, rock{x, y, s, inW})
	}
	sort.Slice(rocks, func(i, j int) bool { return rocks[i].y < rocks[j].y })
	var out []svg.Item
	for _, k := range rocks {
		set := moss
		if rng.F() < 0.85*(1-env.Warm(k.x)) {
			set = snow
		}
		id := set[rng.Int(len(set))]
		flip := 1.0
		if rng.F() < 0.5 {
			flip = -1
		}
		var kids []string
		if k.inWater {
			ring := svg.E("ellipse", svg.A("cx", "0", "cy", "2", "rx", "36", "ry", "7", "fill", "none", "stroke", "#fff", "stroke-width", "1.6", "opacity", "0.6"),
				animation.Animate(env, "rx", []string{"34", "46", "34"}, rng.R(2, 4), animation.Opts{Phase: rng.F(), Ease: true}),
				animation.Animate(env, "opacity", []string{"0.7", "0.2", "0.7"}, rng.R(2, 4), animation.Opts{Phase: rng.F(), Ease: true}))
			kids = append(kids, ring)
		}
		kids = append(kids, svg.Use(id, ""))
		out = append(out, svg.Item{Y: k.y, S: svg.G(svg.A("transform", svg.Xf(k.x, k.y, k.s*flip, k.s)), kids...)})
	}
	return out
}
