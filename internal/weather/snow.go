package weather

import (
	"github.com/alpineflow/alpineflow/internal/animation"
	"github.com/alpineflow/alpineflow/internal/svg"
)

// Snowfall draws four depth layers of seamless looping snow, fading out
// toward the sunny east.
func Snowfall(doc *svg.Doc, env *svg.Env) string {
	if env.Snow <= 0 {
		return ""
	}
	rng := env.RNG("snow")
	soft := doc.RadialGrad("sf", svg.Stops(0.0, "#ffffff", 0.95, 0.5, "#ffffff", 0.55, 1.0, "#ffffff", 0.0))
	mask := doc.HMask(false, 0.42, 0.8)
	type layer struct {
		count    int
		rmin     float64
		rmax     float64
		dur      float64
		drift    float64
		op       float64
		softFlak bool
	}
	layers := []layer{
		{220, 0.7, 1.3, 30, 60, 0.6, false},
		{150, 1.2, 2.0, 21, 90, 0.75, false},
		{80, 2.0, 3.2, 14, 120, 0.85, true},
		{34, 3.5, 6, 9.5, 150, 0.9, true},
	}
	var out []string
	w := env.VW * 0.84
	for _, l := range layers {
		var flakes []string
		n := int(float64(l.count) * env.Snow * env.VW / 1920)
		for i := 0; i < n; i++ {
			x, y := rng.R(-40, w), rng.R(0, 1080)
			r := rng.R(l.rmin, l.rmax)
			if l.softFlak {
				flakes = append(flakes, svg.E("circle", svg.A("cx", svg.I(x), "cy", svg.I(y), "r", svg.F(r), "fill", soft)))
			} else {
				flakes = append(flakes, svg.E("circle", svg.A("cx", svg.I(x), "cy", svg.I(y), "r", svg.F(r))))
			}
		}
		tile := doc.ID("sn")
		doc.Def(svg.E("g", svg.A("id", tile, "fill", "#ffffff", "fill-opacity", svg.F(l.op)), flakes...))
		fall := animation.Transform(env, "translate", []string{"0 0", svg.N(l.drift, 1080)}, l.dur, animation.Opts{Phase: rng.F()})
		sway := animation.Transform(env, "translate", []string{"-14 0", "14 0", "-14 0"}, l.dur/3.4, animation.Opts{Phase: rng.F(), Ease: true})
		inner := []string{svg.Use(tile, "")}
		if !animation.Off(env) {
			inner = append(inner, svg.Use(tile, svg.A("y", "-1080")), svg.Use(tile, svg.A("x", svg.F(-l.drift), "y", "-1080")))
		}
		out = append(out, svg.G("", svg.G("", svg.G("", inner...), fall), sway))
	}
	return svg.G(svg.A("mask", mask), out...)
}
