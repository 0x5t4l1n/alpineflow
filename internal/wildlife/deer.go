// Package wildlife draws the deer, fawns, rabbits and butterflies. All
// animals are original vector paths; limbs, heads and ears are animated
// individually.
package wildlife

import (
	"github.com/alpineflow/alpineflow/internal/animation"
	"github.com/alpineflow/alpineflow/internal/svg"
)

// Kind selects the deer anatomy.
type Kind int

// Deer kinds.
const (
	Doe Kind = iota
	Stag
	Fawn
)

// GaitPeriod is the leg cycle in seconds; Stride is the ground speed in
// local units per second that matches it so feet do not slide.
const (
	GaitPeriod = 2.4
	Stride     = 19.8
)

type coat struct{ top, mid, belly, dark, far string }

var coats = map[Kind]coat{
	Doe:  {"#a0663a", "#c98f58", "#f0dcb8", "#5d3a20", "#80502c"},
	Stag: {"#8c5630", "#b47a46", "#e8d2ac", "#4a2d18", "#6e4325"},
	Fawn: {"#b47a44", "#d9a066", "#f6e6c6", "#6a4528", "#946034"},
}

func leg(env *svg.Env, rng *svg.RNG, c coat, fill string, hind, walk bool, phase float64, a0 float64, lenScale float64) string {
	up := "M-5 0C-6 9-4 17-3 22L3 22C4 16 6 8 5 0Z"
	if hind {
		up = "M-6 -2C-9 8-5 17-3 22L3 22C4 16 8 6 6 -2Z"
	}
	lower := "M-2.6 0L-2 20L2 20L2.6 0Z"
	hoof := "M-2.5 19L2.5 19L3.2 24.5L-3.2 24.5Z"
	var swing, flex string
	if walk {
		swing = animation.Transform(env, "rotate", []string{"-18", "18", "-18"}, GaitPeriod, animation.Opts{Phase: phase, KeyTimes: []float64{0, 0.6, 1}})
		flex = animation.Transform(env, "rotate", []string{"0", "0", "40", "0"}, GaitPeriod, animation.Opts{Phase: phase, KeyTimes: []float64{0, 0.6, 0.8, 1}})
		if hind {
			flex = animation.Transform(env, "rotate", []string{"0", "0", "-30", "0"}, GaitPeriod, animation.Opts{Phase: phase, KeyTimes: []float64{0, 0.6, 0.8, 1}})
		}
	}
	lowerG := svg.G(svg.A("transform", "translate(0 22)"),
		svg.G(svg.A("transform", "rotate(0)"), svg.Path(lower, "fill", fill), svg.Path(hoof, "fill", c.dark), flex))
	return svg.G(svg.A("transform", "scale(1 "+svg.F(lenScale)+")"),
		svg.G(svg.A("transform", "rotate("+svg.F(a0)+")"), svg.Path(up, "fill", fill), lowerG, swing))
}

// Deer defines a deer symbol and returns its id. walk animates the legs;
// otherwise the animal stands and grazes.
func Deer(doc *svg.Doc, env *svg.Env, rng *svg.RNG, kind Kind, walk bool) string {
	id := doc.ID("dr")
	c := coats[kind]
	lenScale := 1.0
	lift := 0.0
	if kind == Fawn {
		lenScale = 1.22
		lift = 46 * 0.22
	}
	_, bodyFill := doc.LinearGrad("db", 0, -74, 0, -34, true, svg.Stops(0.0, c.top, 1.0, 0.55, c.mid, 1.0, 1.0, c.belly, 1.0))
	ph := rng.F()
	// Hips: far legs use the darker colour and opposite phases to the near ones.
	legAt := func(x, y float64, far, hind bool, p float64, a0 float64) string {
		fill := c.mid
		if far {
			fill = c.far
		}
		return svg.G(svg.A("transform", svg.Translate(x, y-lift)), leg(env, rng, c, fill, hind, walk, p, a0, lenScale))
	}
	a := 10.0
	legsFar := legAt(26, -45, true, false, ph+0.5, a) + legAt(-24, -47, true, true, ph, -a)
	legsNear := legAt(29, -45, false, false, ph, -a) + legAt(-27, -47, false, true, ph+0.5, a)
	if !walk {
		legsFar = legAt(26, -45, true, false, 0, 4) + legAt(-24, -47, true, true, 0, -6)
		legsNear = legAt(29, -45, false, false, 0, -3) + legAt(-27, -47, false, true, 0, 5)
	}

	torso := "M-36 -52C-36 -66-22 -72-6 -70C8 -69 18 -72 26 -70C36 -68 40 -58 38 -48C36 -40 28 -36 16 -37C2 -38-14 -36-26 -39C-34 -41-38 -46-36 -52Z"
	belly := "M-30 -42C-14 -37 2 -39 16 -38C26 -38 34 -41 37 -47C32 -43 24 -41 14 -41C0 -41-16 -40-30 -42Z"
	thigh := svg.E("ellipse", svg.A("cx", "-26", "cy", "-52", "rx", "13", "ry", "16", "fill", c.top, "opacity", "0.18"))
	shoulder := svg.E("ellipse", svg.A("cx", "26", "cy", "-55", "rx", "10", "ry", "13", "fill", c.top, "opacity", "0.14"))
	var spots string
	if kind == Fawn {
		for i := 0; i < 22; i++ {
			spots += svg.E("circle", svg.A("cx", svg.F(rng.R(-30, 28)), "cy", svg.F(rng.R(-69, -52)), "r", svg.F(rng.R(1.1, 2.1)), "fill", "#fff8e6", "opacity", "0.85"))
		}
	}
	rump := svg.Path("M-37 -50C-39 -56-37 -62-33 -64C-30 -58-30 -52-33 -46Z", "fill", c.belly, "opacity", "0.8")
	tail := svg.G("", svg.Path("M-35 -62C-42 -66-45 -60-43 -53C-40 -53-37 -55-35 -56Z", "fill", "#fbf1dc"),
		animation.Rock(env, 14, -35, -60, 3.2, rng.F()))

	// Neck and head.
	neck := "M20 -70C28 -82 36 -94 45 -101L58 -96C50 -86 44 -74 42 -58Z"
	if kind == Stag {
		neck = "M18 -70C26 -84 34 -96 44 -102L60 -95C52 -86 46 -72 44 -56Z"
	}
	throat := svg.Path("M50 -90C52 -82 49 -72 45 -62C46 -74 46 -84 50 -90Z", "fill", c.belly, "opacity", "0.9")
	head := "M44 -105C50 -109 58 -107 64 -101C70 -97 76 -93 80 -90C82 -88 81 -84 77 -84C70 -85 62 -88 56 -92L50 -94C46 -96 43 -101 44 -105Z"
	mane := ""
	if kind == Stag {
		mane = svg.Path("M22 -72C30 -86 38 -98 46 -104L52 -98C46 -88 40 -76 38 -64Z", "fill", c.dark, "opacity", "0.55")
	}
	earS := 1.0
	if kind == Fawn {
		earS = 1.25
	}
	ear := func(far bool, ph float64) string {
		fill := bodyFill
		if far {
			fill = c.far
		}
		d := "M49 -104C43 -112 38 -118 35 -123C44 -121 52 -115 55 -106Z"
		return svg.G(svg.A("transform", "translate(49 -105) scale("+svg.F(earS)+") translate(-49 105)"),
			svg.G("", svg.Path(d, "fill", fill), svg.Path("M48 -105C44 -111 41 -115 39 -118C45 -116 50 -112 52 -106Z", "fill", "#e9b9a0", "opacity", "0.8"),
				animation.Transform(env, "rotate", []string{"0 49 -105", "0 49 -105", "-16 49 -105", "0 49 -105", "0 49 -105", "9 49 -105", "0 49 -105"}, 7.5, animation.Opts{Phase: ph, KeyTimes: []float64{0, 0.4, 0.43, 0.47, 0.8, 0.84, 0.88}})))
	}
	var antlers string
	if kind == Stag {
		a := func(dx, op string, w string) string {
			return svg.Path("M53 -107C52 -121 57 -134 51 -150M53 -117L63 -126M52 -127L43 -138M54 -134L63 -143M51 -144L45 -154", "fill", "none", "stroke", "#c2a878", "stroke-width", w, "stroke-linecap", "round", "opacity", op, "transform", "translate("+dx+" 0)")
		}
		antlers = a("-7", "0.6", "2.2") + a("0", "1", "2.8")
	}
	eye := svg.E("circle", svg.A("cx", "62", "cy", "-99", "r", "1.7", "fill", "#1e1209"))
	eyeHi := svg.E("circle", svg.A("cx", "62.6", "cy", "-99.6", "r", "0.5", "fill", "#fff"))
	nose := svg.E("ellipse", svg.A("cx", "79.5", "cy", "-87", "rx", "2.6", "ry", "2", "fill", "#2a1a12"))
	muzzle := svg.Path("M70 -90C75 -89 79 -88 80 -85C77 -83 71 -85 68 -88Z", "fill", c.belly, "opacity", "0.9")
	headG := svg.G("", ear(true, rng.F()), svg.Path(head, "fill", bodyFill), muzzle, nose, eye, eyeHi, ear(false, rng.F()), antlers)
	// head dips relative to the neck.
	var neckAnim, headAnim string
	switch {
	case walk:
		neckAnim = animation.Transform(env, "rotate", []string{"-2 28 -64", "3 28 -64", "-2 28 -64"}, GaitPeriod, animation.Opts{Phase: ph, Ease: true})
	default:
		kt := []float64{0, 0.12, 0.22, 0.3, 0.38, 0.46, 0.52, 0.66, 0.8, 1}
		nv := []float64{0, 0, 60, 63, 59, 63, 61, 6, 3, 0}
		hv := []float64{0, 0, 38, 41, 36, 41, 38, -4, 5, 0}
		var ns, hs []string
		for i := range nv {
			ns = append(ns, svg.N(nv[i], 28, -64))
			hs = append(hs, svg.N(hv[i], 48, -98))
		}
		neckAnim = animation.Transform(env, "rotate", ns, 17, animation.Opts{Phase: ph, KeyTimes: kt, Ease: true})
		headAnim = animation.Transform(env, "rotate", hs, 17, animation.Opts{Phase: ph, KeyTimes: kt, Ease: true})
	}
	headWrap := svg.G("", headG, headAnim)
	neckG := svg.G("", svg.Path(neck, "fill", bodyFill), mane, throat, headWrap, neckAnim)

	shadow := svg.E("ellipse", svg.A("cx", "0", "cy", "1", "rx", "52", "ry", "6", "fill", "#102016", "opacity", "0.28"))
	body := svg.G("", svg.Path(torso, "fill", bodyFill), svg.Path(belly, "fill", c.belly, "opacity", "0.7"), thigh, shoulder, rump, spots, tail)
	bob := animation.Transform(env, "translate", []string{"0 0", "0 -1.4", "0 0"}, GaitPeriod/2, animation.Opts{Phase: ph, Ease: true})
	var inner string
	if walk {
		inner = svg.G("", body, neckG, bob)
	} else {
		inner = svg.G("", body, neckG)
	}
	doc.Def(svg.E("g", svg.A("id", id), shadow, legsFar, svg.G(svg.A("transform", svg.Translate(0, -lift)), inner), legsNear))
	return id
}
