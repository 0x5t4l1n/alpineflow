// Package weather draws the sky, sun, clouds, fog, snowfall, birds and the
// drifting nature particles (leaves, pollen, fireflies).
package weather

import (
	"github.com/alpineflow/alpineflow/internal/animation"
	"github.com/alpineflow/alpineflow/internal/svg"
)

// SunPos is the sun centre in virtual coordinates.
func SunPos(env *svg.Env) svg.Pt { return svg.Pt{X: env.VW * 0.655, Y: 185} }

// Sky paints the open sky, cool in the west and golden in the east, plus the sun.
func Sky(doc *svg.Doc, env *svg.Env) string {
	vw := env.VW
	_, base := doc.LinearGrad("sky", 0, 0, 0, 700, true, svg.Stops(0.0, "#3f78c4", 1.0, 0.55, "#8fb9e6", 1.0, 1.0, "#e4eef8", 1.0))
	_, cool := doc.LinearGrad("skc", 0, 0, vw, 0, true, svg.Stops(0.0, "#a9b9cf", 0.7, 0.5, "#a9b9cf", 0.18, 0.75, "#a9b9cf", 0.0))
	sun := SunPos(env)
	glow := doc.RadialGrad("skg", svg.Stops(0.0, "#fff4c8", 0.95, 0.18, "#ffe6a0", 0.55, 0.55, "#ffd67a", 0.14, 1.0, "#ffd67a", 0.0), "cx", "0.5", "cy", "0.5", "r", "0.5")
	disc := doc.RadialGrad("skd", svg.Stops(0.0, "#ffffff", 1.0, 0.5, "#fffbe6", 1.0, 1.0, "#ffe9a8", 1.0), "cx", "0.5", "cy", "0.5", "r", "0.5")
	halo := svg.E("circle", svg.A("cx", svg.F(sun.X), "cy", svg.F(sun.Y), "r", "380", "fill", glow),
		animation.Animate(env, "r", []string{"360", "420", "360"}, 14, animation.Opts{Ease: true}),
		animation.Animate(env, "opacity", []string{"0.85", "1", "0.85"}, 14, animation.Opts{Ease: true}))
	return svg.G("",
		svg.E("rect", svg.A("width", svg.I(vw), "height", "1080", "fill", base)),
		svg.E("rect", svg.A("width", svg.I(vw), "height", "760", "fill", cool)),
		halo,
		svg.E("circle", svg.A("cx", svg.F(sun.X), "cy", svg.F(sun.Y), "r", "46", "fill", disc)),
	)
}
