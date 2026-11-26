// Package animation emits native SVG SMIL elements. Every helper returns an
// empty string for static renders so scenes need no special casing.
package animation

import (
	"strconv"
	"strings"

	"github.com/alpineflow/alpineflow/internal/svg"
)

// Opts tunes an animation.
type Opts struct {
	Phase    float64   // 0..1 fraction of the duration to start "in the past"
	Begin    float64   // absolute begin in seconds (positive)
	KeyTimes []float64 // optional explicit key times
	Ease     bool      // spline easing between values
	Discrete bool
	Fill     string // "freeze" to hold the end state
	Once     bool   // play once instead of looping
	Additive bool   // additive="sum"
}

// Speed converts a nominal duration into the one used for the intensity.
func Speed(env *svg.Env, d float64) float64 {
	return d / (0.5 + 0.5*env.Intensity)
}

// Amp scales an amplitude by the animation intensity.
func Amp(env *svg.Env, a float64) float64 { return a * env.Intensity }

// Off reports whether animations are disabled.
func Off(env *svg.Env) bool { return env.Static || env.Intensity <= 0 }

func common(env *svg.Env, dur float64, o Opts, n int) string {
	d := Speed(env, dur)
	a := svg.A("dur", ft(d)+"s")
	switch {
	case o.Phase != 0:
		a += svg.A("begin", ft(-o.Phase*d)+"s")
	case o.Begin != 0:
		a += svg.A("begin", ft(o.Begin)+"s")
	}
	if o.Once {
		a += svg.A("fill", "freeze")
	} else {
		a += svg.A("repeatCount", "indefinite")
	}
	if o.Fill != "" {
		a += svg.A("fill", o.Fill)
	}
	if o.Additive {
		a += svg.A("additive", "sum")
	}
	kt := o.KeyTimes
	if kt == nil && n > 1 && (o.Ease || o.Discrete) {
		kt = make([]float64, n)
		for i := range kt {
			kt[i] = float64(i) / float64(n-1)
		}
	}
	if kt != nil {
		parts := make([]string, len(kt))
		for i, k := range kt {
			parts[i] = strconv.FormatFloat(k, 'f', 3, 64)
		}
		a += svg.A("keyTimes", strings.Join(parts, ";"))
		switch {
		case o.Discrete:
			a += svg.A("calcMode", "discrete")
		case o.Ease:
			sp := make([]string, len(kt)-1)
			for i := range sp {
				sp[i] = ".45 0 .55 1"
			}
			a += svg.A("calcMode", "spline", "keySplines", strings.Join(sp, ";"))
		}
	}
	return a
}

func ft(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }

// Animate emits <animate> for a presentation attribute.
func Animate(env *svg.Env, attr string, values []string, dur float64, o Opts) string {
	if Off(env) {
		return ""
	}
	return "<animate" + svg.A("attributeName", attr, "values", strings.Join(values, ";")) + common(env, dur, o, len(values)) + "/>"
}

// Transform emits <animateTransform>.
func Transform(env *svg.Env, typ string, values []string, dur float64, o Opts) string {
	if Off(env) {
		return ""
	}
	return "<animateTransform" + svg.A("attributeName", "transform", "type", typ, "values", strings.Join(values, ";")) + common(env, dur, o, len(values)) + "/>"
}

// Motion emits <animateMotion> along a path relative to the element origin.
func Motion(env *svg.Env, path string, dur float64, o Opts, rotate bool) string {
	if Off(env) {
		return ""
	}
	a := svg.A("path", path) + common(env, dur, o, 0)
	if rotate {
		a += svg.A("rotate", "auto")
	}
	return "<animateMotion" + a + "/>"
}

// Sway returns a slow skewX ping-pong around the origin (base of the plant).
func Sway(env *svg.Env, amp, dur, phase float64) string {
	a := svg.F(Amp(env, amp))
	b := svg.F(-Amp(env, amp))
	return Transform(env, "skewX", []string{b, a, b}, dur, Opts{Phase: phase, Ease: true})
}

// Rock returns a rotate ping-pong about (cx, cy).
func Rock(env *svg.Env, amp, cx, cy, dur, phase float64) string {
	p := func(a float64) string { return svg.N(a, cx, cy) }
	return Transform(env, "rotate", []string{p(-Amp(env, amp)), p(Amp(env, amp)), p(-Amp(env, amp))}, dur, Opts{Phase: phase, Ease: true})
}

// Wander builds a smooth closed looping path of relative offsets for drifting
// particles. The path starts at 0,0 so the static pose equals the base pose.
func Wander(rng *svg.RNG, radius float64, n int) string {
	pts := []svg.Pt{{X: 0, Y: 0}}
	for i := 1; i < n; i++ {
		pts = append(pts, svg.Pt{X: rng.R(-radius, radius), Y: rng.R(-radius, radius) * 0.7})
	}
	return svg.Smooth(pts, true)
}
