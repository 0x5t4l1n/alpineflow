package weather

import (
	"math"

	"github.com/alpineflow/alpineflow/internal/animation"
	"github.com/alpineflow/alpineflow/internal/svg"
)

func cloudShape(rng *svg.RNG, w, h float64) string {
	n := 5 + rng.Int(4)
	d := "M" + svg.I(-w/2) + " 0"
	px := -w / 2
	for i := 1; i <= n; i++ {
		t := float64(i) / float64(n)
		x := -w/2 + w*t
		y := 0.0
		if i < n {
			y = -h * math.Sin(math.Pi*t) * rng.R(0.55, 1.0)
		}
		r := math.Hypot(x-px, y)/2*rng.R(1.05, 1.5) + 4
		d += "A" + svg.I(r) + " " + svg.I(r) + " 0 0 1 " + svg.I(x) + " " + svg.I(y)
		px = x
	}
	return d + "Q" + svg.I(0) + " " + svg.I(h*0.12) + " " + svg.I(-w/2) + " 0Z"
}

// Clouds drifts slow cumulus across the whole sky.
func Clouds(doc *svg.Doc, env *svg.Env) string {
	rng := env.RNG("clouds")
	_, cool := doc.LinearGrad("cc", 0, 0, 0, 1, false, svg.Stops(0.0, "#f1f5fa", 1.0, 0.55, "#d5dfeb", 1.0, 1.0, "#aebdd0", 1.0))
	_, warm := doc.LinearGrad("cw", 0, 0, 0, 1, false, svg.Stops(0.0, "#ffffff", 1.0, 0.55, "#fff1d6", 1.0, 1.0, "#e9d5ba", 1.0))
	var syms [2][]string
	for k, fill := range []string{cool, warm} {
		for v := 0; v < 4; v++ {
			w := rng.R(240, 420)
			h := rng.R(50, 95)
			id := doc.ID("cl")
			doc.Def(svg.E("g", svg.A("id", id),
				svg.Path(cloudShape(rng, w, h), "fill", fill),
				svg.E("ellipse", svg.A("cx", svg.F(w*0.08), "cy", svg.F(-h*0.1), "rx", svg.F(w*0.3), "ry", svg.F(h*0.25), "fill", "#ffffff", "opacity", "0.35"))))
			syms[k] = append(syms[k], id)
		}
	}
	var out []string
	n := int(math.Round(9 * env.VW / 1920))
	for i := 0; i < n; i++ {
		x0 := rng.R(0, env.VW)
		y := rng.R(50, 330)
		s := rng.R(0.5, 1.5) * (0.6 + y/500)
		set := syms[0]
		if rng.F() < env.Warm(x0) {
			set = syms[1]
		}
		id := set[rng.Int(len(set))]
		travel := env.VW + 900*s
		move := animation.Transform(env, "translate", []string{"0 0", svg.N(travel, 0)}, rng.R(200, 380), animation.Opts{Phase: rng.F()})
		inner := svg.G(svg.A("opacity", svg.F(rng.R(0.7, 0.95))), svg.Use(id, ""), move)
		out = append(out, svg.G(svg.A("transform", svg.Xf(x0-450*s, y, s, s)), inner))
	}
	return svg.G("", out...)
}

// Fog returns drifting fog banks centred on y with the given height. strength is 0..1.
func Fog(doc *svg.Doc, env *svg.Env, label string, y, height, strength float64, count int) string {
	rng := env.RNG("fog" + label)
	cool := doc.RadialGrad("fc", svg.Stops(0.0, "#dce8f6", 0.85, 0.6, "#dce8f6", 0.4, 1.0, "#dce8f6", 0.0))
	warm := doc.RadialGrad("fo", svg.Stops(0.0, "#f6efd8", 0.8, 0.6, "#f6efd8", 0.36, 1.0, "#f6efd8", 0.0))
	var out []string
	for i := 0; i < count; i++ {
		x := (float64(i) + rng.R(0.1, 0.9)) * env.VW / float64(count)
		rx := rng.R(260, 520)
		ry := height * rng.R(0.35, 0.6)
		fill := cool
		if rng.F() < env.Warm(x) {
			fill = warm
		}
		el := svg.E("ellipse", svg.A("cx", "0", "cy", "0", "rx", svg.F(rx), "ry", svg.F(ry), "fill", fill, "opacity", svg.F(strength*rng.R(0.6, 1))),
			animation.Animate(env, "opacity", []string{svg.F(strength * 0.55), svg.F(strength), svg.F(strength * 0.55)}, rng.R(20, 40), animation.Opts{Phase: rng.F(), Ease: true}))
		mv := animation.Transform(env, "translate", []string{svg.N(-rng.R(60, 160), 0), svg.N(rng.R(60, 160), rng.R(-8, 8)), svg.N(-rng.R(60, 160), 0)}, rng.R(40, 80), animation.Opts{Phase: rng.F(), Ease: true})
		out = append(out, svg.G(svg.A("transform", svg.Translate(x, y+rng.R(-0.3, 0.3)*height)), svg.G("", el, mv)))
	}
	return svg.G("", out...)
}
