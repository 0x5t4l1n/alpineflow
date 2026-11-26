// Package landscape composes every layer into the final document.
package landscape

import (
	"fmt"
	"sort"

	"github.com/alpineflow/alpineflow/internal/forest"
	"github.com/alpineflow/alpineflow/internal/water"
	"github.com/alpineflow/alpineflow/internal/wildlife"

	"github.com/alpineflow/alpineflow/internal/mountains"
	"github.com/alpineflow/alpineflow/internal/svg"
	"github.com/alpineflow/alpineflow/internal/weather"
)

// Config holds every user-facing knob.
type Config struct {
	Width, Height                    int
	Seed                             int64
	Forest, Mountain, Snow, Wildlife float64
	Animation                        float64
	Static                           bool
}

// Default returns the 1920x1080 defaults.
func Default() Config {
	return Config{Width: 1920, Height: 1080, Seed: 42, Forest: 1, Mountain: 1, Snow: 1, Wildlife: 1, Animation: 1}
}

// Generate renders the SVG document.
func Generate(c Config) (string, error) {
	if c.Width < 160 || c.Height < 90 || c.Width > 16000 || c.Height > 9000 {
		return "", fmt.Errorf("unsupported size %dx%d", c.Width, c.Height)
	}
	env := svg.NewEnv(c.Width, c.Height, c.Seed)
	env.Forest, env.Mountain, env.Snow, env.Wildlife = c.Forest, c.Mountain, c.Snow, c.Wildlife
	env.Intensity = c.Animation
	env.Static = c.Static
	doc := svg.NewDoc(env)
	river := water.New(env)

	doc.Add(weather.Sky(doc, env), weather.Clouds(doc, env))
	for i, l := range mountains.Layers(doc, env) {
		doc.Add(l)
		doc.Add(weather.Fog(doc, env, "m"+fmt.Sprint(i), 520+float64(i)*42, 120, 0.55-0.08*float64(i), 5))
		if i == 1 {
			doc.Add(weather.Birds(doc, env))
		}
	}
	hills := forest.Hills(doc, env)
	for i, h := range hills {
		doc.Add(h)
		doc.Add(weather.Fog(doc, env, "h"+fmt.Sprint(i), 640+float64(i)*40, 90, 0.5, 5))
	}
	doc.Add(forest.Meadow(doc, env), river.Draw(doc))

	var items []svg.Item
	items = append(items, river.Rocks(doc)...)
	items = append(items, forest.Trees(doc, env, river, wildlife.Zones(env))...)
	items = append(items, forest.Rows(doc, env, river)...)
	items = append(items, wildlife.Items(doc, env, river)...)
	sort.SliceStable(items, func(i, j int) bool { return items[i].Y < items[j].Y })
	for _, it := range items {
		doc.Add(it.S)
	}

	doc.Add(river.Mist(doc))
	doc.Add(weather.Fog(doc, env, "g", 800, 100, 0.2, 5))
	doc.Add(weather.Rays(doc, env))
	doc.Add(weather.Leaves(doc, env), weather.Pollen(doc, env), wildlife.Butterflies(doc, env), weather.Fireflies(doc, env))
	doc.Add(weather.Snowfall(doc, env))
	doc.Add(grade(doc, env))
	return doc.String("AlpineFlow animated mountain landscape"), nil
}

// grade adds the cool/warm colour grade and a gentle vignette over everything.
func grade(doc *svg.Doc, env *svg.Env) string {
	_, lr := doc.LinearGrad("gr", 0, 0, env.VW, 0, true, svg.Stops(0.0, "#7fa6e0", 0.16, 0.5, "#a8c0e0", 0.0, 1.0, "#ffd27a", 0.14))
	_, vg := doc.LinearGrad("gv", 0, 0, 0, 1080, true, svg.Stops(0.0, "#0a1830", 0.0, 0.72, "#0a1830", 0.0, 1.0, "#0a1a12", 0.34))
	size := svg.A("width", svg.I(env.VW), "height", "1080")
	return svg.G("", svg.E("rect", size+svg.A("fill", lr)), svg.E("rect", size+svg.A("fill", vg)))
}
