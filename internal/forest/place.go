package forest

import (
	"math"

	"github.com/alpineflow/alpineflow/internal/animation"
	"github.com/alpineflow/alpineflow/internal/svg"
	"github.com/alpineflow/alpineflow/internal/water"
)

// Trees places the mid-ground forest and the large framing trees.
func Trees(doc *svg.Doc, env *svg.Env, river *water.River, avoid []svg.Rect) []svg.Item {
	rng := env.RNG("trees")
	levels := []float64{0, 0, 0.35, 0.35, 0.8, 0.8, 1, 1}
	var pines []string
	for _, l := range levels {
		pines = append(pines, pine(doc, rng, l))
	}
	var leafy []string
	for h := 0; h < 4; h++ {
		leafy = append(leafy, broadleaf(doc, rng, h))
	}
	pick := func(x float64) (string, float64) {
		w := env.Warm(x)
		if rng.F() < w*0.78 {
			return leafy[rng.Int(len(leafy))], 1.0
		}
		var li int
		switch r := rng.F(); {
		case r < w*w:
			li = rng.Int(2)
		case r < 0.15+w*0.6:
			li = 2 + rng.Int(2)
		default:
			li = 4 + rng.Int(4)
		}
		return pines[li], 0.5
	}
	mk := func(x, y, s float64) svg.Item {
		id, swayK := pick(x)
		flip := 1.0
		if rng.F() < 0.5 {
			flip = -1
		}
		in := svg.G("", svg.Use(id, ""), animation.Transform(env, "rotate", []string{svg.N(-animation.Amp(env, 1.5*swayK+0.4), 0, 0), svg.N(animation.Amp(env, 1.5*swayK+0.4), 0, 0), svg.N(-animation.Amp(env, 1.5*swayK+0.4), 0, 0)}, rng.R(5, 10), animation.Opts{Phase: rng.F(), Ease: true}))
		return svg.Item{Y: y, S: svg.G(svg.A("transform", svg.Xf(x, y, s*flip, s)), in)}
	}
	var items []svg.Item
	n := int(380 * svg.Clamp(env.Forest, 0.1, 2.2) * env.VW / 1920)
	for i := 0; i < n; i++ {
		y := 704 + 300*math.Pow(rng.F(), 1.55)
		x := rng.R(-30, env.VW+30)
		s := 0.3 + (y-700)/300*0.95
		if y > water.Y0 && math.Abs(x-river.X(y)) < river.HW(y)+26*s {
			continue
		}
		if y > 810 && y < 1000 && x > 150 && x < env.VW-150 && rng.F() < 0.65 {
			continue
		}
		if y < GroundTop(env, x)+6 {
			continue
		}
		if rng.F() < 0.62*(1-env.Warm(x)) {
			continue
		}
		blocked := false
		for _, r := range avoid {
			if r.Contains(x, y) {
				blocked = true
			}
		}
		if blocked {
			continue
		}
		items = append(items, mk(x, y, s*rng.R(0.85, 1.2)))
	}
	// Framing trees nearest to the viewer.
	edge := []float64{-10, 120, env.VW - 70, env.VW + 10, env.VW - 230}
	for _, x := range edge {
		if rng.F() < 0.9 {
			items = append(items, mk(x+rng.R(-30, 30), 1130+rng.R(0, 60), rng.R(2.5, 3.5)))
		}
	}
	return items
}
