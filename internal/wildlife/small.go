package wildlife

import (
	"github.com/alpineflow/alpineflow/internal/animation"
	"github.com/alpineflow/alpineflow/internal/svg"
)

// Rabbit defines a rabbit symbol (facing right) in the given coat colours.
func Rabbit(doc *svg.Doc, env *svg.Env, rng *svg.RNG, coat, belly, dark string) string {
	id := doc.ID("rb")
	ear := func(dx, rot float64, fill string) string {
		return svg.G(svg.A("transform", "translate("+svg.F(dx)+" 0)"), svg.G("",
			svg.Path("M12 -21C10 -32 12 -39 15 -37C17 -32 16 -26 15 -21Z", "fill", fill),
			svg.Path("M13 -23C12 -30 13 -34 14.5 -34C15.2 -30 14.8 -26 14.5 -23Z", "fill", "#f0b8b0", "opacity", "0.8"),
			animation.Transform(env, "rotate", []string{"0 13 -21", "0 13 -21", svg.N(rot, 13, -21), "0 13 -21", "0 13 -21"}, 5.5, animation.Opts{Phase: rng.F(), KeyTimes: []float64{0, 0.3, 0.36, 0.42, 1}, Ease: true})))
	}
	headSpec := []float64{0, 0, 16, 0, 16, 0, 0}
	var hv []string
	for _, a := range headSpec {
		hv = append(hv, svg.N(a, 11, -13))
	}
	nibble := animation.Transform(env, "rotate", hv, 6, animation.Opts{Phase: rng.F(), KeyTimes: []float64{0, 0.45, 0.52, 0.6, 0.67, 0.74, 1}, Ease: true})
	head := svg.G("", ear(-3, -10, dark), svg.Path("M8 -15C9 -22 16 -23 20 -18C23 -15 22 -12 18 -11C14 -10 9 -10 8 -15Z", "fill", coat),
		svg.E("circle", svg.A("cx", "16.5", "cy", "-17.5", "r", "1.4", "fill", "#1c120c")),
		svg.E("ellipse", svg.A("cx", "21.8", "cy", "-15", "rx", "1.4", "ry", "1.1", "fill", "#d98a8a")),
		ear(0, 8, coat), nibble)
	doc.Def(svg.E("g", svg.A("id", id),
		svg.E("ellipse", svg.A("cx", "0", "cy", "1", "rx", "17", "ry", "3", "fill", "#102016", "opacity", "0.25")),
		svg.Path("M-13 0C-17 -9-10 -17 0 -17C9 -17 14 -10 12 0Z", "fill", coat),
		svg.Path("M-8 0C-9 -6-3 -9 3 -8C8 -8 10 -4 10 0Z", "fill", belly, "opacity", "0.9"),
		svg.E("ellipse", svg.A("cx", "-6", "cy", "-8", "rx", "8", "ry", "8", "fill", dark, "opacity", "0.3")),
		svg.E("circle", svg.A("cx", "-14", "cy", "-7", "r", "3.2", "fill", "#ffffff")),
		svg.E("ellipse", svg.A("cx", "10", "cy", "-1", "rx", "3.4", "ry", "1.6", "fill", coat)),
		head))
	return id
}

// Butterfly defines a butterfly symbol; wings inherit the fill colour of the <use>.
func Butterfly(doc *svg.Doc, env *svg.Env, flap float64, phase float64) string {
	id := doc.ID("bf")
	wing := "M0 0C4 -9 14 -13 17 -8C18 -3 10 1 0 0ZM0 0C8 2 14 5 11 10C7 12 2 6 0 0Z"
	mirror := "M0 0C-4 -9-14 -13-17 -8C-18 -3-10 1 0 0ZM0 0C-8 2-14 5-11 10C-7 12-2 6 0 0Z"
	spots := svg.E("circle", svg.A("cx", "11", "cy", "-6", "r", "2", "fill", "#ffffff", "opacity", "0.7")) + svg.E("circle", svg.A("cx", "-11", "cy", "-6", "r", "2", "fill", "#ffffff", "opacity", "0.7"))
	flapAnim := animation.Transform(env, "scale", []string{"1 1", "0.18 1", "1 1"}, flap, animation.Opts{Phase: phase, Ease: true})
	doc.Def(svg.E("g", svg.A("id", id),
		svg.G("", svg.Path(wing), svg.Path(mirror), svg.Path(wing+mirror, "fill", "none", "stroke", "#2a1a10", "stroke-width", "0.8", "stroke-opacity", "0.55"), spots, flapAnim),
		svg.E("ellipse", svg.A("cx", "0", "cy", "1", "rx", "1.2", "ry", "6", "fill", "#2a1a10")),
		svg.Path("M0 -4C-2 -9-4 -11-6 -11M0 -4C2 -9 4 -11 6 -11", "fill", "none", "stroke", "#2a1a10", "stroke-width", "0.6")))
	return id
}
