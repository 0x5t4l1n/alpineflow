// Package water draws the river, its waterfalls, reflections, ripples, mist
// and the moss-covered rocks along the banks.
package water

import (
	"math"

	"github.com/alpineflow/alpineflow/internal/animation"
	"github.com/alpineflow/alpineflow/internal/svg"
)

// Y range of the river and waterfall lip positions.
const (
	Y0 = 440.0
	Y1 = 1110.0
)

// Falls lists the y position of each waterfall lip.
var Falls = []float64{668, 812, 968}

// River describes the centreline and width of the river.
type River struct{ env *svg.Env }

// New creates the river geometry.
func New(env *svg.Env) *River { return &River{env: env} }

// X is the centreline x at height y.
func (r *River) X(y float64) float64 {
	t := svg.Smoothstep(Y0, 900, y)
	return r.env.Cx + 95*math.Sin((y-Y0)/150+0.5)*(0.12+0.88*t) + 12*math.Sin((y-Y0)/41)*(1-t)
}

// HW is the half width at height y.
func (r *River) HW(y float64) float64 {
	d := math.Max(y-Y0, 0)
	return 3 + 5.9e-4*d*d
}

// Left and Right are the bank x positions.
func (r *River) Left(y float64) float64  { return r.X(y) - r.HW(y) }
func (r *River) Right(y float64) float64 { return r.X(y) + r.HW(y) }

// FallHeight returns the drop height of a waterfall at lip y.
func FallHeight(y float64) float64 { return 16 + (y-640)*0.13 }

func (r *River) outline(grow float64) string {
	var l, rr []svg.Pt
	for y := Y0; y <= Y1; y += 14 {
		w := r.HW(y) + grow*(0.4+(y-Y0)/400)
		l = append(l, svg.Pt{X: r.X(y) - w, Y: y})
		rr = append(rr, svg.Pt{X: r.X(y) + w, Y: y})
	}
	for i, j := 0, len(rr)-1; i < j; i, j = i+1, j-1 {
		rr[i], rr[j] = rr[j], rr[i]
	}
	return svg.Smooth(l, false) + "L" + svg.F(rr[0].X) + " " + svg.F(rr[0].Y) + svg.Smooth(rr, false)[len("M"+svg.F(rr[0].X)+" "+svg.F(rr[0].Y)):] + "Z"
}

// Draw returns the water body with everything that lives on the surface.
func (r *River) Draw(doc *svg.Doc) string {
	env := r.env
	rng := env.RNG("river")
	shapeID := doc.ID("rv")
	doc.Def(svg.E("path", svg.A("id", shapeID, "d", r.outline(0))))
	clipID := doc.ID("rc")
	doc.Def(svg.E("clipPath", svg.A("id", clipID), svg.Use(shapeID, "")))
	_, bankFill := doc.LinearGrad("rb", 0, Y0, 0, Y1, true, svg.Stops(0.0, "#5c6f6a", 0.0, 0.25, "#4f6a58", 0.55, 1.0, "#33503a", 0.7))
	_, bodyFill := doc.LinearGrad("rw", 0, Y0, 0, Y1, true, svg.Stops(0.0, "#bcdcec", 1.0, 0.18, "#7fb7d2", 1.0, 0.6, "#3f8ab0", 1.0, 1.0, "#2a6f98", 1.0))
	_, westFill := doc.LinearGrad("rx", 0, 0, env.VW, 0, true, svg.Stops(0.0, "#e6f1fb", 0.45, 0.5, "#e6f1fb", 0.0, 1.0, "#e6f1fb", 0.0))
	_, eastFill := doc.LinearGrad("ry", 0, 0, env.VW, 0, true, svg.Stops(0.0, "#ffd77a", 0.0, 0.5, "#ffd77a", 0.0, 1.0, "#f6c65a", 0.38))
	clip := svg.A("clip-path", "url(#"+clipID+")")

	out := []string{
		svg.Path(r.outline(10), "fill", bankFill),
		svg.Use(shapeID, svg.A("fill", bodyFill)),
		svg.Use(shapeID, svg.A("fill", westFill)),
		svg.Use(shapeID, svg.A("fill", eastFill)),
		svg.Use(shapeID, svg.A("fill", "none", "stroke", "#21495a", "stroke-opacity", "0.5", "stroke-width", "2")),
	}
	var in []string

	// Reflections of the banks and sky.
	skyRefl := doc.RadialGrad("rs", svg.Stops(0.0, "#ffffff", 0.55, 1.0, "#ffffff", 0.0))
	for i := 0; i < 26; i++ {
		y := rng.R(Y0+120, Y1-20)
		hw := r.HW(y)
		side := 1.0
		if i%2 == 0 {
			side = -1
		}
		x := r.X(y) + side*hw*rng.R(0.55, 0.95)
		warm := env.Warm(x)
		col := svg.Mix("#e8f3ff", "#2d6b3a", warm)
		w := hw * rng.R(0.05, 0.14)
		h := rng.R(30, 90) * (0.4 + (y-Y0)/500)
		g := svg.E("rect", svg.A("x", svg.F(-w/2), "y", "0", "width", svg.F(w), "height", svg.F(h), "rx", svg.F(w/2), "fill", col, "opacity", svg.F(rng.R(0.1, 0.28))),
			animation.Animate(env, "opacity", []string{"0.12", "0.3", "0.12"}, rng.R(5, 9), animation.Opts{Phase: rng.F(), Ease: true}))
		in = append(in, svg.G(svg.A("transform", svg.Translate(x, y)), svg.G("", g, animation.Transform(env, "translate", []string{"0 0", svg.N(rng.R(-4, 4), 0), "0 0"}, rng.R(6, 10), animation.Opts{Phase: rng.F(), Ease: true}))))
	}
	// Sky reflections: broad soft ellipses in the middle of the stream.
	for i := 0; i < 10; i++ {
		y := rng.R(Y0+150, Y1-40)
		rx := r.HW(y) * rng.R(0.25, 0.5)
		in = append(in, svg.E("ellipse", svg.A("cx", svg.F(r.X(y)+rng.R(-0.3, 0.3)*r.HW(y)), "cy", svg.F(y), "rx", svg.F(rx), "ry", svg.F(rx*0.12), "fill", skyRefl),
			animation.Animate(env, "opacity", []string{"0.3", "0.9", "0.3"}, rng.R(6, 11), animation.Opts{Phase: rng.F(), Ease: true})))
	}

	// Flowing current lines.
	for i := 0; i < 34; i++ {
		u := rng.R(-0.94, 0.94)
		ys := rng.R(Y0+10, Y1-300)
		ye := math.Min(Y1, ys+rng.R(220, 520))
		var pts []svg.Pt
		wob := rng.R(0, 6)
		for y := ys; y <= ye; y += 26 {
			pts = append(pts, svg.Pt{X: r.X(y) + u*r.HW(y) + math.Sin(y/40+wob)*3*(0.3+(y-Y0)/500), Y: y})
		}
		if len(pts) < 3 {
			continue
		}
		wd := 0.8 + (ys-Y0)/700*2.4
		period := rng.R(90, 200)
		dash := svg.N(period*0.2, period*0.8)
		col := svg.Mix("#ffffff", "#fff4cf", env.Warm(r.X(ys)))
		anim := animation.Animate(env, "stroke-dashoffset", []string{"0", svg.F(-period)}, rng.R(5, 10)*period/140, animation.Opts{Phase: rng.F()})
		in = append(in, svg.E("path", svg.A("d", svg.Smooth(pts, false), "fill", "none", "stroke", col, "stroke-width", svg.F(wd), "stroke-linecap", "round",
			"stroke-opacity", svg.F(rng.R(0.18, 0.42)), "stroke-dasharray", dash), anim))
	}
	// Sun glints, mostly on the east half of the water.
	for i := 0; i < 34; i++ {
		y := rng.R(Y0+160, Y1-30)
		x := r.X(y) + rng.R(-0.85, 0.85)*r.HW(y)
		rx := rng.R(3, 9) * (0.5 + (y-Y0)/600)
		in = append(in, svg.E("ellipse", svg.A("cx", svg.F(x), "cy", svg.F(y), "rx", svg.F(rx), "ry", svg.F(rx*0.16), "fill", "#fffbe8", "opacity", "0"),
			animation.Animate(env, "opacity", []string{"0", svg.F(rng.R(0.5, 0.95)), "0", "0"}, rng.R(3, 7), animation.Opts{Phase: rng.F(), KeyTimes: []float64{0, 0.2, 0.45, 1}})))
	}
	// Ripples.
	for i := 0; i < 16; i++ {
		y := rng.R(Y0+200, Y1-30)
		x := r.X(y) + rng.R(-0.8, 0.8)*r.HW(y)
		k := 0.5 + (y-Y0)/600
		dur := rng.R(4, 8)
		ph := rng.F()
		in = append(in, svg.E("ellipse", svg.A("cx", svg.F(x), "cy", svg.F(y), "rx", "4", "ry", "1", "fill", "none", "stroke", "#ffffff", "stroke-width", "1.2", "opacity", "0"),
			animation.Animate(env, "rx", []string{"3", svg.F(26 * k)}, dur, animation.Opts{Phase: ph}),
			animation.Animate(env, "ry", []string{"0.8", svg.F(26 * k * 0.18)}, dur, animation.Opts{Phase: ph}),
			animation.Animate(env, "opacity", []string{"0.7", "0"}, dur, animation.Opts{Phase: ph})))
	}
	// Waterfalls on top of the surface.
	for _, fy := range Falls {
		in = append(in, r.fall(doc, rng, fy))
	}
	// The narrow mountain course: foaming cascades.
	for _, cy := range []float64{478, 520, 566, 614} {
		hw := r.HW(cy)
		var pts []svg.Pt
		for y := cy; y < cy+34; y += 6 {
			pts = append(pts, svg.Pt{X: r.X(y) + math.Sin(y/5)*hw*0.5, Y: y})
		}
		in = append(in, svg.E("path", svg.A("d", svg.Smooth(pts, false), "fill", "none", "stroke", "#ffffff", "stroke-width", svg.F(1.4+hw*0.35), "stroke-linecap", "round", "stroke-opacity", "0.8", "stroke-dasharray", "7 9"),
			animation.Animate(env, "stroke-dashoffset", []string{"0", "-16"}, 0.9, animation.Opts{Phase: rng.F()})))
	}
	out = append(out, svg.G(clip, in...))
	// White foam along the banks.
	for _, side := range []float64{-1, 1} {
		var pts []svg.Pt
		for y := Y0 + 60; y <= Y1; y += 20 {
			pts = append(pts, svg.Pt{X: r.X(y) + side*(r.HW(y)-1.5), Y: y})
		}
		out = append(out, svg.E("path", svg.A("d", svg.Smooth(pts, false), "fill", "none", "stroke", "#ffffff", "stroke-width", "2.5", "stroke-opacity", "0.55", "stroke-dasharray", "22 14 6 18", "stroke-linecap", "round"),
			animation.Animate(env, "stroke-dashoffset", []string{"0", "-60"}, 7, animation.Opts{})))
	}
	return svg.G("", out...)
}

func (r *River) fall(doc *svg.Doc, rng *svg.RNG, ly float64) string {
	env := r.env
	hf := FallHeight(ly)
	by := ly + hf
	_, fill := doc.LinearGrad("fw", 0, ly, 0, by, true, svg.Stops(0.0, "#b9dcee", 0.9, 0.5, "#e2f3fb", 0.85, 1.0, "#ffffff", 0.95))
	bow := r.HW(ly) * 0.12
	curve := func(u float64) float64 { return math.Sin(math.Pi * (u + 1) / 2) }
	edgeY := func(base, u float64) float64 { return base - bow*curve(u) }
	var top, bot []svg.Pt
	for k := 0; k <= 10; k++ {
		u := float64(k)/5 - 1
		top = append(top, svg.Pt{X: r.X(ly) + u*(r.HW(ly)+6), Y: edgeY(ly, u)})
		bot = append(bot, svg.Pt{X: r.X(by) + u*(r.HW(by)+6), Y: edgeY(by, u) + bow*0.5})
	}
	rev := make([]svg.Pt, len(bot))
	for i := range bot {
		rev[len(bot)-1-i] = bot[i]
	}
	var kids []string
	kids = append(kids, svg.Path(svg.Poly(append(append([]svg.Pt{}, top...), rev...), true, svg.F), "fill", fill))
	// darker water ribbons between the white streaks
	for i := 0; i < int(r.HW(ly)/9); i++ {
		u := rng.R(-0.95, 0.95)
		kids = append(kids, svg.E("path", svg.A("d", "M"+svg.F(r.X(ly)+u*r.HW(ly))+" "+svg.F(edgeY(ly, u))+"L"+svg.F(r.X(by)+u*r.HW(by))+" "+svg.F(edgeY(by, u)+bow*0.5), "stroke", "#5f9fc4", "stroke-opacity", "0.4", "stroke-width", svg.F(rng.R(3, 6))),
			animation.Animate(env, "stroke-opacity", []string{"0.2", "0.5", "0.2"}, rng.R(1.2, 2.5), animation.Opts{Phase: rng.F(), Ease: true})))
	}
	// streaks
	n := int(r.HW(ly) / 3.2)
	for i := 0; i < n; i++ {
		u := rng.R(-0.97, 0.97)
		x0, x1 := r.X(ly)+u*r.HW(ly), r.X(by)+u*r.HW(by)
		y0, y1 := edgeY(ly, u), edgeY(by, u)+bow*0.5
		period := rng.R(14, 34)
		kids = append(kids, svg.E("path", svg.A("d", "M"+svg.F(x0)+" "+svg.F(y0)+"L"+svg.F(x1)+" "+svg.F(y1), "stroke", "#ffffff", "stroke-width", svg.F(rng.R(1, 2.6)), "stroke-opacity", svg.F(rng.R(0.5, 0.9)), "stroke-dasharray", svg.N(period*0.45, period*0.55), "stroke-linecap", "round"),
			animation.Animate(env, "stroke-dashoffset", []string{"0", svg.F(-period)}, rng.R(0.5, 0.9), animation.Opts{Phase: rng.F()})))
	}
	// dark rock lip along the crest
	kids = append(kids, svg.Path(svg.Poly(top, false, svg.F), "fill", "none", "stroke", "#1d4650", "stroke-width", "2.6", "stroke-opacity", "0.55", "stroke-linejoin", "round"))
	// foam at the base
	for i := 0; i < int(r.HW(by)/8); i++ {
		x := r.X(by) + rng.R(-1, 1)*r.HW(by)
		rx := rng.R(8, 22)
		kids = append(kids, svg.E("ellipse", svg.A("cx", svg.F(x), "cy", svg.F(by+bow*0.5-bow*curve(x/r.HW(by)-r.X(by)/r.HW(by))+rng.R(-2, 5)), "rx", svg.F(rx), "ry", svg.F(rx*0.26), "fill", "#ffffff", "opacity", "0.8"),
			animation.Animate(env, "rx", []string{svg.F(rx * 0.7), svg.F(rx * 1.2), svg.F(rx * 0.7)}, rng.R(1.2, 2.4), animation.Opts{Phase: rng.F(), Ease: true}),
			animation.Animate(env, "opacity", []string{"0.5", "0.9", "0.5"}, rng.R(1.4, 2.6), animation.Opts{Phase: rng.F(), Ease: true})))
	}
	return svg.G("", kids...)
}

// Mist returns the drifting mist that hovers above each waterfall base.
func (r *River) Mist(doc *svg.Doc) string {
	env := r.env
	rng := env.RNG("mist")
	g := doc.RadialGrad("mi", svg.Stops(0.0, "#ffffff", 0.7, 0.55, "#eef7ff", 0.3, 1.0, "#eef7ff", 0.0))
	var out []string
	for _, fy := range Falls {
		by := fy + FallHeight(fy)
		hw := r.HW(by)
		for k := 0; k < 4; k++ {
			x := r.X(by) + rng.R(-0.9, 0.9)*hw
			rx := hw * rng.R(0.45, 0.8)
			ry := rx * rng.R(0.28, 0.4)
			el := svg.E("ellipse", svg.A("cx", "0", "cy", "0", "rx", svg.F(rx), "ry", svg.F(ry), "fill", g),
				animation.Animate(env, "opacity", []string{"0.45", "0.95", "0.45"}, rng.R(6, 10), animation.Opts{Phase: rng.F(), Ease: true}))
			mv := animation.Transform(env, "translate", []string{"0 0", svg.N(rng.R(-26, 26), -rng.R(8, 22)), "0 0"}, rng.R(9, 16), animation.Opts{Phase: rng.F(), Ease: true})
			out = append(out, svg.G(svg.A("transform", svg.Translate(x, by-ry*0.6)), svg.G("", el, mv)))
		}
	}
	return svg.G("", out...)
}
