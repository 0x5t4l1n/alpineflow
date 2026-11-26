package svg

import (
	"fmt"
	"strings"
)

// Env carries the shared, read-only generation context.
type Env struct {
	W, H      int     // output size in pixels
	VW, VH    float64 // virtual canvas; VH is always 1080
	Scale     float64 // pixels per virtual unit
	Seed      int64
	Forest    float64 // 0..2 density multiplier
	Mountain  float64
	Snow      float64
	Wildlife  float64
	Intensity float64 // animation intensity; 0 means static
	Static    bool
	Cx        float64 // horizontal centre of the virtual canvas
}

// NewEnv derives the virtual canvas from the output size.
func NewEnv(w, h int, seed int64) *Env {
	s := float64(h) / 1080
	return &Env{W: w, H: h, VW: float64(w) / s, VH: 1080, Scale: s, Seed: seed,
		Forest: 1, Mountain: 1, Snow: 1, Wildlife: 1, Intensity: 1, Cx: float64(w) / s / 2}
}

// RNG derives an independent stream for a named subsystem.
func (e *Env) RNG(label string) *RNG { return NewRNG(uint64(e.Seed) ^ hashLabel(label)) }

// Noise derives a named noise source.
func (e *Env) Noise(label string) Noise { return NewNoise(uint64(e.Seed) ^ hashLabel(label)) }

// Warm is 0 in the snowy west and 1 in the sunny east, with a wide blend.
func (e *Env) Warm(x float64) float64 { return Smoothstep(0.28, 0.72, x/e.VW) }

// Doc assembles the final SVG document.
type Doc struct {
	Env  *Env
	defs []string
	body []string
	n    int
}

// NewDoc creates an empty document.
func NewDoc(env *Env) *Doc { return &Doc{Env: env} }

// ID returns a unique identifier with the given prefix.
func (d *Doc) ID(prefix string) string {
	d.n++
	return fmt.Sprintf("%s%d", prefix, d.n)
}

// Def appends to <defs>.
func (d *Doc) Def(s ...string) { d.defs = append(d.defs, s...) }

// Add appends drawable content.
func (d *Doc) Add(s ...string) { d.body = append(d.body, s...) }

// LinearGrad defines a gradient and returns its url() reference.
func (d *Doc) LinearGrad(prefix string, x1, y1, x2, y2 float64, user bool, stops string) (string, string) {
	id := d.ID(prefix)
	a := A("id", id, "x1", F(x1), "y1", F(y1), "x2", F(x2), "y2", F(y2))
	if user {
		a += A("gradientUnits", "userSpaceOnUse")
	}
	d.Def(E("linearGradient", a, stops))
	return id, "url(#" + id + ")"
}

// RadialGrad defines a radial gradient (objectBoundingBox) and returns its url().
func (d *Doc) RadialGrad(prefix string, stops string, extra ...string) string {
	id := d.ID(prefix)
	d.Def(E("radialGradient", A(append([]string{"id", id}, extra...)...), stops))
	return "url(#" + id + ")"
}

// String renders the complete document.
func (d *Doc) String(title string) string {
	e := d.Env
	var sb strings.Builder
	sb.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ` + fmt.Sprint(e.W) + " " + fmt.Sprint(e.H) +
		`" width="` + fmt.Sprint(e.W) + `" height="` + fmt.Sprint(e.H) + `" preserveAspectRatio="xMidYMid slice" role="img" aria-label="` + title + `">`)
	sb.WriteString("<title>" + title + "</title>")
	sb.WriteString("<defs>" + strings.Join(d.defs, "") + "</defs>")
	sb.WriteString(`<g transform="scale(` + fmt.Sprintf("%.4f", e.Scale) + `)">`)
	sb.WriteString(strings.Join(d.body, ""))
	sb.WriteString("</g></svg>\n")
	return sb.String()
}

// Rect is an axis-aligned region used to keep areas clear.
type Rect struct{ X0, X1, Y0, Y1 float64 }

// Contains reports whether the point lies inside the rectangle.
func (r Rect) Contains(x, y float64) bool { return x >= r.X0 && x <= r.X1 && y >= r.Y0 && y <= r.Y1 }

// Item is a drawable with a depth key (its ground y); items are painted
// back to front so rocks, trees, grass and animals interleave correctly.
type Item struct {
	Y float64
	S string
}

// HMask defines a horizontal luminance mask over the whole canvas. With
// east=true the right side is visible, otherwise the left. from/to are
// fractions of the width where the ramp starts and ends.
func (d *Doc) HMask(east bool, from, to float64) string {
	a, b := "#000", "#fff"
	if !east {
		a, b = b, a
	}
	e := d.Env
	_, g := d.LinearGrad("mk", 0, 0, e.VW, 0, true, Stops(0.0, a, 1.0, from, a, 1.0, to, b, 1.0, 1.0, b, 1.0))
	id := d.ID("mm")
	d.Def(E("mask", A("id", id, "maskUnits", "userSpaceOnUse", "x", "0", "y", "0", "width", I(e.VW), "height", "1080"),
		E("rect", A("width", I(e.VW), "height", "1080", "fill", g))))
	return "url(#" + id + ")"
}
