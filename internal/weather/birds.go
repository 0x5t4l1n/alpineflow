package weather

import (
	"github.com/alpineflow/alpineflow/internal/animation"
	"github.com/alpineflow/alpineflow/internal/svg"
)

// Birds sends a few distant flocks gliding across the sky with flapping wings.
func Birds(doc *svg.Doc, env *svg.Env) string {
	rng := env.RNG("birds")
	wing := func(a, b float64) string {
		return "M-10 " + svg.F(a) + "Q-5 " + svg.F(b) + " 0 0Q5 " + svg.F(b) + " 10 " + svg.F(a)
	}
	var syms []string
	for _, dur := range []float64{0.9, 1.1, 1.35} {
		id := doc.ID("bd")
		vals := []string{wing(-6, -5), wing(-1, -2), wing(5, 1), wing(-1, -2), wing(-6, -5)}
		doc.Def(svg.E("path", svg.A("id", id, "d", vals[0], "fill", "none", "stroke", "#1f2d3d", "stroke-width", "1.7", "stroke-linecap", "round", "stroke-linejoin", "round"),
			animation.Animate(env, "d", vals, dur, animation.Opts{Ease: true})))
		syms = append(syms, id)
	}
	var out []string
	flocks := 4
	for f := 0; f < flocks; f++ {
		y0 := rng.R(70, 330)
		dy := rng.R(-90, 60)
		dir := 1.0
		x0 := -140.0
		path := "M0 0C" + svg.N(env.VW*0.3, rng.R(-50, 50), env.VW*0.6, rng.R(-50, 50), env.VW+280, dy)
		if f%2 == 1 {
			dir = -1
			x0 = env.VW + 140
			path = "M0 0C" + svg.N(-env.VW*0.3, rng.R(-50, 50), -env.VW*0.6, rng.R(-50, 50), -env.VW-280, dy)
		}
		var kids []string
		members := 3 + rng.Int(5)
		for m := 0; m < members; m++ {
			k := float64(m)
			off := svg.Pt{X: -dir * (k*14 + rng.R(0, 8)), Y: (k - float64(members)/2) * 7 * (float64(m%2)*2 - 1)}
			sc := rng.R(0.7, 1.3) * 0.8
			kids = append(kids, svg.Use(syms[rng.Int(3)], svg.A("transform", svg.Xf(off.X, off.Y, sc*dir, sc))))
		}
		bob := animation.Transform(env, "translate", []string{"0 0", "0 -7", "0 0"}, rng.R(3, 5), animation.Opts{Phase: rng.F(), Ease: true})
		g := svg.G("", append(kids, bob)...)
		motion := animation.Motion(env, path, rng.R(75, 125), animation.Opts{Phase: rng.F()}, false)
		start := x0
		if animation.Off(env) {
			start = env.VW * rng.R(0.2, 0.8)
		}
		out = append(out, svg.G(svg.A("transform", svg.Translate(start, y0)), g, motion))
	}
	return svg.G("", out...)
}
