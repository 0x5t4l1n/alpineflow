package weather

import (
	"math"

	"github.com/alpineflow/alpineflow/internal/animation"
	"github.com/alpineflow/alpineflow/internal/svg"
)

// Rays returns the sun shafts and dappled light beams passing through the forest.
func Rays(doc *svg.Doc, env *svg.Env) string {
	rng := env.RNG("rays")
	sun := SunPos(env)
	var out []string
	for i := 0; i < 11; i++ {
		ang := (60 + 75*float64(i)/10 + rng.R(-4, 4)) * math.Pi / 180 // from +x, pointing downward
		length := 1500.0
		spread := rng.R(0.015, 0.04)
		dir := svg.Pt{X: math.Cos(ang), Y: math.Sin(ang)}
		l := ang - spread
		r := ang + spread
		p1 := svg.Pt{X: sun.X + math.Cos(l)*length, Y: sun.Y + math.Sin(l)*length}
		p2 := svg.Pt{X: sun.X + math.Cos(r)*length, Y: sun.Y + math.Sin(r)*length}
		_, fill := doc.LinearGrad("rg", sun.X, sun.Y, sun.X+dir.X*length, sun.Y+dir.Y*length, true, svg.Stops(0.0, "#fff6c8", 0.0, 0.15, "#fff2b8", 0.2, 0.6, "#ffe9a0", 0.08, 1.0, "#ffe9a0", 0.0))
		base := rng.R(0.5, 1)
		poly := svg.Poly([]svg.Pt{sun, p1, p2}, true, svg.I)
		out = append(out, svg.E("path", svg.A("d", poly, "fill", fill, "opacity", svg.F(base)),
			animation.Animate(env, "opacity", []string{svg.F(base * 0.3), svg.F(base), svg.F(base * 0.3)}, rng.R(9, 17), animation.Opts{Phase: rng.F(), Ease: true})))
	}
	// Soft vertical light shafts falling through the canopy of the sunny forest.
	_, beam := doc.LinearGrad("rb", 0, 0, 0, 1, false, svg.Stops(0.0, "#fff3b0", 0.0, 0.25, "#fff3b0", 0.32, 0.7, "#ffeaa0", 0.14, 1.0, "#ffeaa0", 0.0))
	for i := 0; i < 8; i++ {
		x := rng.R(env.VW*0.52, env.VW*0.98)
		w := rng.R(28, 80)
		top := rng.R(560, 700)
		h := rng.R(260, 420)
		sk := rng.R(-0.35, -0.12)
		beamEl := svg.E("rect", svg.A("x", svg.F(-w/2), "y", "0", "width", svg.F(w), "height", svg.F(h), "fill", beam, "transform", "skewX("+svg.F(sk*57)+")"),
			animation.Animate(env, "opacity", []string{"0.25", "1", "0.25"}, rng.R(7, 14), animation.Opts{Phase: rng.F(), Ease: true}))
		out = append(out, svg.G(svg.A("transform", svg.Translate(x, top)), beamEl))
	}
	return svg.G("", out...)
}

// Leaves drops a handful of leaves from the canopy of the sunny forest.
func Leaves(doc *svg.Doc, env *svg.Env) string {
	rng := env.RNG("leaves")
	leafA := doc.ID("lf")
	doc.Def(svg.E("path", svg.A("id", leafA, "d", "M0 0C4 -4 10 -3 14 0C10 4 4 4 0 0Z M0 0L14 0", "stroke", "#00000033", "stroke-width", "0.5")))
	leafB := doc.ID("lf")
	doc.Def(svg.E("path", svg.A("id", leafB, "d", "M0 0C3 -6 11 -6 13 0C10 3 4 5 0 0Z")))
	cols := []string{"#7cc142", "#a6d440", "#f2c14e", "#e8913a", "#c9602f", "#5aa83a"}
	var out []string
	n := int(24 * math.Max(0.4, env.Forest) * env.VW / 1920)
	for i := 0; i < n; i++ {
		x, y := rng.R(env.VW*0.45, env.VW*1.0), rng.R(560, 700)
		fall := rng.R(300, 450)
		sw := rng.R(25, 60)
		path := "M0 0C" + svg.N(sw, fall*0.2, -sw, fall*0.45, sw*0.5, fall*0.65) + "S" + svg.N(-sw*0.6, fall*0.9, 0, fall)
		dur := rng.R(16, 28)
		ph := rng.F()
		spin := animation.Transform(env, "rotate", []string{svg.N(rng.R(-40, 0)), svg.N(rng.R(60, 140)), svg.N(rng.R(-40, 0))}, rng.R(3, 6), animation.Opts{Phase: rng.F(), Ease: true})
		flip := animation.Transform(env, "scale", []string{"1 1", "1 0.25", "1 1"}, rng.R(1.5, 3), animation.Opts{Phase: rng.F(), Ease: true})
		leaf := svg.G(svg.A("fill", svg.Pick(rng, cols)), svg.G("", svg.G("", svg.Use(svg.Pick(rng, []string{leafA, leafB}), svg.A("transform", "scale("+svg.F(rng.R(0.6, 1.1))+")")), flip), spin))
		fade := animation.Animate(env, "opacity", []string{"0", "1", "1", "0"}, dur, animation.Opts{Phase: ph, KeyTimes: []float64{0, 0.06, 0.9, 1}})
		mot := animation.Motion(env, path, dur, animation.Opts{Phase: ph}, false)
		out = append(out, svg.G(svg.A("transform", svg.Translate(x, y)), svg.G("", leaf, fade), mot))
	}
	return svg.G("", out...)
}

// Pollen floats golden motes through the sunlight.
func Pollen(doc *svg.Doc, env *svg.Env) string {
	rng := env.RNG("pollen")
	g := doc.RadialGrad("pg", svg.Stops(0.0, "#fffbd0", 1.0, 0.4, "#ffe88a", 0.7, 1.0, "#ffe27a", 0.0))
	id := doc.ID("pl")
	doc.Def(svg.E("circle", svg.A("id", id, "r", "4", "fill", g)))
	var out []string
	n := int(70 * env.VW / 1920)
	for i := 0; i < n; i++ {
		x, y := rng.R(env.VW*0.42, env.VW), rng.R(540, 1040)
		s := rng.R(0.35, 1.0) * (0.6 + (y-500)/700)
		el := svg.Use(id, svg.A("transform", "scale("+svg.F(s)+")"))
		tw := svg.G("", el, animation.Animate(env, "opacity", []string{"0.2", "1", "0.2"}, rng.R(3, 8), animation.Opts{Phase: rng.F(), Ease: true}))
		out = append(out, svg.G(svg.A("transform", svg.Translate(x, y)), tw, animation.Motion(env, animation.Wander(rng, rng.R(30, 80), 5), rng.R(20, 46), animation.Opts{Phase: rng.F()}, false)))
	}
	return svg.G("", out...)
}

// Fireflies glow softly in the shade of the foreground.
func Fireflies(doc *svg.Doc, env *svg.Env) string {
	rng := env.RNG("fireflies")
	warm := doc.RadialGrad("fw", svg.Stops(0.0, "#ffffe0", 1.0, 0.25, "#f2ff8a", 0.85, 0.6, "#c8f55a", 0.25, 1.0, "#c8f55a", 0.0))
	cool := doc.RadialGrad("fk", svg.Stops(0.0, "#ffffff", 1.0, 0.25, "#cdeeff", 0.85, 0.6, "#9fd4ff", 0.25, 1.0, "#9fd4ff", 0.0))
	a, b := doc.ID("ff"), doc.ID("ff")
	doc.Def(svg.E("circle", svg.A("id", a, "r", "9", "fill", warm)), svg.E("circle", svg.A("id", b, "r", "9", "fill", cool)))
	var out []string
	n := int(36 * env.Wildlife * env.VW / 1920)
	for i := 0; i < n; i++ {
		x, y := rng.R(0, env.VW), rng.R(740, 1050)
		id := a
		if rng.F() > env.Warm(x)+0.15 {
			id = b
		}
		s := rng.R(0.6, 1.25) * (0.7 + (y-700)/500)
		dur := rng.R(2.4, 5.5)
		blink := animation.Animate(env, "opacity", []string{"0.05", "1", "0.2", "0.9", "0.05"}, dur, animation.Opts{Phase: rng.F(), Ease: true})
		el := svg.G("", svg.Use(id, svg.A("transform", "scale("+svg.F(s)+")")), blink)
		out = append(out, svg.G(svg.A("transform", svg.Translate(x, y)), el, animation.Motion(env, animation.Wander(rng, rng.R(40, 90), 5), rng.R(14, 30), animation.Opts{Phase: rng.F()}, false)))
	}
	return svg.G("", out...)
}
