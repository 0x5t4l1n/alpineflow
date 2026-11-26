package wildlife

import (
	"math"
	"sort"

	"github.com/alpineflow/alpineflow/internal/animation"
	"github.com/alpineflow/alpineflow/internal/svg"
	"github.com/alpineflow/alpineflow/internal/water"
)

func depthScale(y float64) float64 { return 0.5 + (y-700)/200*0.9 }

// Items returns the deer, fawns and rabbits as depth-sorted items.
func Items(doc *svg.Doc, env *svg.Env, river *water.River) []svg.Item {
	if env.Wildlife <= 0 {
		return nil
	}
	rng := env.RNG("wildlife")
	var items []svg.Item
	dens := env.Wildlife

	leftOf := func(y, pad float64) float64 { return river.Left(y) - pad }
	rightOf := func(y, pad float64) float64 { return river.Right(y) + pad }

	vw := env.VW
	specs := plan(env)
	for _, sp := range specs {
		if dens < sp.minDens {
			continue
		}
		s := depthScale(sp.y)
		if sp.kind == Fawn {
			s *= 0.64
		} else if sp.kind == Stag {
			s *= 1.1
		}
		id := Deer(doc, env, rng, sp.kind, sp.walk)
		var move string
		x := sp.x
		var body string
		if sp.walk {
			dist := Stride * sp.dur // local units
			// Keep walkers on their bank: shorten the loop rather than wade the river.
			limit := math.Inf(1)
			if x < river.X(sp.y) {
				limit = (leftOf(sp.y, 30) - x) / s
				if sp.face < 0 {
					limit = (x + 100) / s
				}
			} else {
				limit = (vw + 100 - x) / s
				if sp.face < 0 {
					limit = (x - rightOf(sp.y, 30)) / s
				}
			}
			dur := sp.dur
			if dist > limit {
				dur = limit / Stride
				dist = limit
			}
			if dur < 8 {
				dur = 8
				dist = Stride * 8
			}
			ph := rng.F()
			move = animation.Motion(env, "M0 0L"+svg.F(dist)+" 0", dur, animation.Opts{Phase: ph}, false)
			fade := animation.Animate(env, "opacity", []string{"0", "1", "1", "0"}, dur, animation.Opts{KeyTimes: []float64{0, 0.07, 0.9, 1}, Phase: ph})
			body = svg.G("", svg.G("", svg.Use(id, ""), fade), move)
		} else {
			body = svg.Use(id, "")
		}
		items = append(items, svg.Item{Y: sp.y, S: svg.G(svg.A("transform", svg.Xf(x, sp.y, s*sp.face, s)), body)})
	}

	// Rabbits.
	nr := int(math.Round(5 * dens))
	for i := 0; i < nr; i++ {
		y := rng.R(830, 1050)
		var x float64
		west := i%2 == 0
		if west {
			x = rng.R(0.08*vw, leftOf(y, 90))
		} else {
			x = rng.R(rightOf(y, 90), vw*0.96)
		}
		coat, belly, dark := "#a88b68", "#e9dcc4", "#5b4330"
		if west {
			coat, belly, dark = "#eef2f6", "#ffffff", "#9fb0c2"
		}
		id := Rabbit(doc, env, rng, coat, belly, dark)
		s := depthScale(y) * rng.R(1.0, 1.3)
		face := 1.0
		if rng.F() < 0.5 {
			face = -1
		}
		hop := "M0 0Q8 -14 16 0Q24 -14 32 0Q40 -14 48 0"
		var mv, fl string
		if !animation.Off(env) {
			dur := rng.R(22, 34)
			ph := rng.F()
			mv = "<animateMotion" + svg.A("path", hop, "dur", svg.F(dur)+"s", "begin", svg.F(-ph*dur)+"s", "repeatCount", "indefinite", "calcMode", "linear",
				"keyPoints", "0;0;1;1;0;0", "keyTimes", "0;0.3;0.38;0.62;0.7;1") + "/>"
			fl = "<animateTransform" + svg.A("attributeName", "transform", "type", "scale", "values", "1 1;-1 1;1 1", "keyTimes", "0;0.5;0.95", "calcMode", "discrete", "dur", svg.F(dur)+"s", "begin", svg.F(-ph*dur)+"s", "repeatCount", "indefinite") + "/>"
		}
		body := svg.G("", svg.G("", svg.Use(id, ""), fl), mv)
		items = append(items, svg.Item{Y: y, S: svg.G(svg.A("transform", svg.Xf(x, y, s*face, s)), body)})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Y < items[j].Y })
	return items
}

// Butterflies flutters coloured butterflies through the sunny meadow.
func Butterflies(doc *svg.Doc, env *svg.Env) string {
	if env.Wildlife <= 0 {
		return ""
	}
	rng := env.RNG("butterflies")
	syms := []string{Butterfly(doc, env, 0.42, 0), Butterfly(doc, env, 0.55, 0.3), Butterfly(doc, env, 0.36, 0.6)}
	cols := []string{"#ff9d2e", "#ffd93d", "#5aa7ff", "#ff7aa8", "#ffffff", "#c78bff"}
	n := int(math.Round(11 * env.Wildlife * env.VW / 1920))
	var out []string
	for i := 0; i < n; i++ {
		x := rng.R(env.VW*0.1, env.VW)
		if rng.F() < 0.8 {
			x = rng.R(env.VW*0.5, env.VW)
		}
		y := rng.R(690, 1010)
		s := 0.45 + (y-700)/300*0.7
		bob := animation.Transform(env, "translate", []string{"0 0", "0 -6", "0 0"}, rng.R(0.7, 1.2), animation.Opts{Phase: rng.F(), Ease: true})
		b := svg.G("", svg.Use(syms[rng.Int(3)], svg.A("fill", svg.Pick(rng, cols), "transform", "scale("+svg.F(s)+")")), bob)
		path := animation.Wander(rng, rng.R(80, 190), 6)
		out = append(out, svg.G(svg.A("transform", svg.Translate(x, y)), b, animation.Motion(env, path, rng.R(18, 36), animation.Opts{Phase: rng.F()}, false)))
	}
	return svg.G("", out...)
}

type spec struct {
	kind    Kind
	walk    bool
	x, y    float64
	face    float64 // +1 right, -1 left
	scale   float64
	dur     float64 // walk loop duration
	minDens float64
}

func plan(env *svg.Env) []spec {
	vw := env.VW
	return []spec{
		{Stag, false, vw * 0.80, 905, -1, 1.0, 0, 0},
		{Doe, true, vw * 0.60, 960, 1, 1.0, 46, 0},
		{Fawn, true, vw*0.60 - 120, 975, 1, 1.0, 46, 0},
		{Doe, false, vw * 0.16, 870, 1, 1.0, 0, 0},
		{Fawn, false, vw * 0.23, 905, -1, 1.0, 0, 0},
		{Stag, true, vw * 0.04, 1000, 1, 1.0, 42, 0.8},
		{Doe, false, vw * 0.9, 1010, -1, 1.0, 0, 1.2},
		{Fawn, true, vw * 0.36, 860, -1, 1.0, 40, 1.4},
	}
}

// Zones returns the regions in front of the animals that trees must avoid.
func Zones(env *svg.Env) []svg.Rect {
	var out []svg.Rect
	for _, sp := range plan(env) {
		if env.Wildlife < sp.minDens {
			continue
		}
		x0, x1 := sp.x-130, sp.x+130
		if sp.walk {
			d := Stride * sp.dur * depthScale(sp.y)
			if sp.face > 0 {
				x1 += d
			} else {
				x0 -= d
			}
		}
		out = append(out, svg.Rect{X0: x0, X1: x1, Y0: sp.y - 5, Y1: sp.y + 200})
	}
	return out
}
