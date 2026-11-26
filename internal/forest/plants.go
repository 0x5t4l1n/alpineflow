package forest

import (
	"math"

	"github.com/alpineflow/alpineflow/internal/animation"
	"github.com/alpineflow/alpineflow/internal/svg"
	"github.com/alpineflow/alpineflow/internal/water"
)

var grassPalettes = [][3]string{
	{"#2d6a2a", "#4f9a36", "#8fcf4c"},
	{"#3a7a2c", "#6aaa38", "#b4de55"},
	{"#4c8a2a", "#8fba3a", "#e6d968"},
	{"#3c5f60", "#6f9a9c", "#c9dfe6"},
	{"#486f72", "#88b0b4", "#eaf4f8"},
}

func tuft(doc *svg.Doc, rng *svg.RNG, pal [3]string) string {
	id := doc.ID("gt")
	var parts [3]string
	n := 9 + rng.Int(6)
	h := rng.R(26, 42)
	for i := 0; i < n; i++ {
		bx := rng.R(-9, 9)
		hh := h * rng.R(0.45, 1)
		bend := rng.R(-0.5, 0.5)*hh*0.7 + bx*0.35
		w := rng.R(1.1, 2.3)
		k := rng.Int(3)
		parts[k] += "M" + svg.N(bx-w, 0) + "Q" + svg.N(bx+bend*0.3, -hh*0.55, bx+bend, -hh) + "Q" + svg.N(bx+bend*0.2+w*0.5, -hh*0.5, bx+w, 0) + "Z"
	}
	doc.Def(svg.E("g", svg.A("id", id), svg.Path(parts[0], "fill", pal[0]), svg.Path(parts[1], "fill", pal[1]), svg.Path(parts[2], "fill", pal[2])))
	return id
}

func fern(doc *svg.Doc, rng *svg.RNG, pal [3]string) string {
	id := doc.ID("fn")
	var rach, lA, lB string
	fronds := 8
	for f := 0; f < fronds; f++ {
		a := (float64(f)/float64(fronds-1) - 0.5) * 2.6 // radians from vertical
		L := rng.R(34, 54) * (1 - 0.25*math.Abs(a)/1.3)
		tip := svg.Pt{X: math.Sin(a) * L, Y: -math.Cos(a) * L * 0.85}
		ctl := svg.Pt{X: math.Sin(a) * L * 0.25, Y: -L * 0.8}
		rach += "M0 0Q" + svg.N(ctl.X, ctl.Y, tip.X, tip.Y)
		for k := 2; k <= 12; k++ {
			t := float64(k) / 12
			p := svg.Pt{X: 2*(1-t)*t*ctl.X + t*t*tip.X, Y: 2*(1-t)*t*ctl.Y + t*t*tip.Y}
			tx, ty := 2*(1-t)*ctl.X+2*t*(tip.X-ctl.X), 2*(1-t)*ctl.Y+2*t*(tip.Y-ctl.Y)
			tl := math.Hypot(tx, ty)
			tx, ty = tx/tl, ty/tl
			l := L*0.27*math.Pow(1-t, 0.7) + 2.5
			for _, side := range []float64{-1, 1} {
				ex := p.X + (-ty*side)*l + tx*l*0.55
				ey := p.Y + (tx*side)*l + ty*l*0.55
				seg := "M" + svg.N(p.X, p.Y) + "L" + svg.N(ex, ey)
				if (k+int(side))%2 == 0 {
					lA += seg
				} else {
					lB += seg
				}
			}
		}
	}
	doc.Def(svg.E("g", svg.A("id", id, "fill", "none", "stroke-linecap", "round"),
		svg.Path(rach, "stroke", pal[0], "stroke-width", "1.4"),
		svg.Path(lA, "stroke", pal[1], "stroke-width", "2.6"),
		svg.Path(lB, "stroke", pal[2], "stroke-width", "2.2")))
	return id
}

var flowerColors = []string{"#ffffff", "#ffd23f", "#a67ad8", "#ff8fb4", "#6aa6ff", "#ff9f43", "#ef5b5b"}

func flower(doc *svg.Doc, rng *svg.RNG, col string) string {
	id := doc.ID("fl")
	h := rng.R(20, 34)
	petals := 5 + rng.Int(2)
	pr := rng.R(4, 6.5)
	var pd string
	for i := 0; i < petals; i++ {
		a := 2 * math.Pi * float64(i) / float64(petals)
		rot := func(x, y float64) (float64, float64) {
			return x*math.Cos(a) - y*math.Sin(a), x*math.Sin(a) + y*math.Cos(a)
		}
		x1, y1 := rot(-pr*0.7, -pr*0.9)
		x2, y2 := rot(0, -pr*1.8)
		x3, y3 := rot(pr*0.7, -pr*0.9)
		pd += "M0 0Q" + svg.N(x1, y1, x2, y2) + "Q" + svg.N(x3, y3, 0, 0) + "Z"
	}
	doc.Def(svg.E("g", svg.A("id", id),
		svg.Path("M0 0Q"+svg.N(rng.R(-4, 4), -h*0.5, 0, -h), "fill", "none", "stroke", "#3d7a34", "stroke-width", "1.5"),
		svg.Path("M0 "+svg.F(-h*0.35)+"q"+svg.N(-8, -3, -9, -9)+"q"+svg.N(7, 0, 9, 9)+"z", "fill", "#4f9a3a"),
		svg.G(svg.A("transform", svg.Translate(0, -h)),
			svg.Path(pd, "fill", col, "stroke", "#00000022", "stroke-width", "0.4"),
			svg.E("circle", svg.A("r", svg.F(pr*0.45), "fill", "#f6b90a")))))
	return id
}

// Rows builds the grass rows (with ferns and wildflowers) as depth items.
func Rows(doc *svg.Doc, env *svg.Env, river *water.River) []svg.Item {
	rng := env.RNG("grass")
	var tufts []string
	for _, p := range grassPalettes {
		tufts = append(tufts, tuft(doc, rng, p), tuft(doc, rng, p))
	}
	var ferns []string
	ferns = append(ferns, fern(doc, rng, [3]string{"#2b5e2a", "#3f8a3a", "#7cc24a"}), fern(doc, rng, [3]string{"#2f6a30", "#5aa23e", "#a6dc58"}), fern(doc, rng, [3]string{"#4a6f66", "#7fa8a0", "#dbe9ef"}))
	var flowers []string
	for _, c := range flowerColors {
		flowers = append(flowers, flower(doc, rng, c), flower(doc, rng, c))
	}
	var items []svg.Item
	dens := svg.Clamp(env.Forest, 0.3, 2)
	for y := 712.0; y < 1100; {
		s := 0.34 + (y-700)/380*1.7
		var kids []string
		segW := rng.R(120, 220)
		x := -40.0
		flush := func(x0 float64, body []string) {
			if len(body) == 0 {
				return
			}
			amp := 2.2 + 1.4*s
			sw := animation.Sway(env, amp, rng.R(4, 8), rng.F())
			kids = append(kids, svg.G(svg.A("transform", svg.Translate(x0, y)), svg.G("", append(body, sw)...)))
		}
		var seg []string
		x0 := x
		for ; x < env.VW+40; x += rng.R(30, 56) * s / math.Sqrt(dens) {
			if x-x0 > segW {
				flush(x0, seg)
				seg = nil
				x0 = x
				segW = rng.R(120, 220)
			}
			if math.Abs(x-river.X(y)) < river.HW(y)-6*s && y > water.Y0 {
				continue
			}
			warm := env.Warm(x)
			dy := rng.R(-4, 4) * s
			k := rng.Int(2)
			var pi int
			r := rng.F()
			switch {
			case r < warm*0.85:
				pi = rng.Int(3)
			case r < 0.95:
				pi = 3
			default:
				pi = 4
			}
			id := tufts[pi*2+k]
			flip := 1.0
			if rng.F() < 0.5 {
				flip = -1
			}
			seg = append(seg, svg.Use(id, svg.A("transform", svg.Xf(x-x0, dy, s*flip*rng.R(0.8, 1.2), s*rng.R(0.8, 1.25)))))
			if rng.F() < 0.03*(0.3+warm) {
				seg = append(seg, svg.G(svg.A("transform", svg.Xf(x-x0+rng.R(-8, 8)*s, dy, s*rng.R(0.55, 0.85), s*rng.R(0.55, 0.85))), svg.Use(ferns[func() int {
					if warm < 0.4 {
						return 2
					}
					return rng.Int(2)
				}()], "")))
			}
			if rng.F() < 0.16*warm*warm+0.012 {
				ci := rng.Int(len(flowerColors))
				if warm < 0.4 {
					ci = []int{0, 4, 2}[rng.Int(3)]
				}
				seg = append(seg, svg.G(svg.A("transform", svg.Xf(x-x0+rng.R(-10, 10)*s, dy+2*s, s*rng.R(0.8, 1.3), s*rng.R(0.8, 1.3))), svg.Use(flowers[ci*2+rng.Int(2)], "")))
			}
		}
		flush(x0, seg)
		items = append(items, svg.Item{Y: y, S: svg.G("", kids...)})
		y += 7 + (y-700)*0.03
	}
	return items
}
