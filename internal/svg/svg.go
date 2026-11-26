// Package svg holds the small toolbox every other package builds on:
// number formatting, element helpers, a deterministic RNG, value noise,
// colour mixing, smooth path helpers and the document assembler.
package svg

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Pt is a 2D point.
type Pt struct{ X, Y float64 }

// F formats a float with at most one decimal and no trailing zeros.
func F(v float64) string {
	s := strconv.FormatFloat(v, 'f', 1, 64)
	s = strings.TrimSuffix(s, ".0")
	if s == "-0" {
		return "0"
	}
	return s
}

// I formats a float as an integer (used for big, low-precision paths).
func I(v float64) string {
	s := strconv.Itoa(int(math.Round(v)))
	if s == "-0" {
		return "0"
	}
	return s
}

// N joins numbers with spaces.
func N(vs ...float64) string {
	parts := make([]string, len(vs))
	for i, v := range vs {
		parts[i] = F(v)
	}
	return strings.Join(parts, " ")
}

var esc = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")

// A builds an attribute string from key, value pairs. Empty values are skipped.
func A(kv ...string) string {
	var sb strings.Builder
	for i := 0; i+1 < len(kv); i += 2 {
		if kv[i+1] == "" {
			continue
		}
		sb.WriteString(" ")
		sb.WriteString(kv[i])
		sb.WriteString(`="`)
		sb.WriteString(esc.Replace(kv[i+1]))
		sb.WriteString(`"`)
	}
	return sb.String()
}

// E builds an element. attrs must come from A (leading space included).
func E(tag, attrs string, kids ...string) string {
	body := strings.Join(kids, "")
	if body == "" {
		return "<" + tag + attrs + "/>"
	}
	return "<" + tag + attrs + ">" + body + "</" + tag + ">"
}

// G builds a group.
func G(attrs string, kids ...string) string { return E("g", attrs, kids...) }

// Use references a definition.
func Use(id, attrs string) string { return "<use href=\"#" + id + "\"" + attrs + "/>" }

// Path builds a path element.
func Path(d string, kv ...string) string { return E("path", A(append([]string{"d", d}, kv...)...)) }

// Translate returns a translate transform string.
func Translate(x, y float64) string { return "translate(" + F(x) + " " + F(y) + ")" }

// Xf returns translate+scale (sx, sy) transform string.
func Xf(x, y, sx, sy float64) string {
	return "translate(" + F(x) + " " + F(y) + ") scale(" + strconv.FormatFloat(sx, 'f', 2, 64) + " " + strconv.FormatFloat(sy, 'f', 2, 64) + ")"
}

// Poly builds a polyline path string (not closed unless asked).
func Poly(pts []Pt, closed bool, prec func(float64) string) string {
	if prec == nil {
		prec = F
	}
	var sb strings.Builder
	for i, p := range pts {
		if i == 0 {
			sb.WriteString("M")
		} else {
			sb.WriteString("L")
		}
		sb.WriteString(prec(p.X))
		sb.WriteString(" ")
		sb.WriteString(prec(p.Y))
	}
	if closed {
		sb.WriteString("Z")
	}
	return sb.String()
}

// Smooth builds a Catmull-Rom spline through pts as cubic Béziers.
func Smooth(pts []Pt, closed bool) string {
	n := len(pts)
	if n < 3 {
		return Poly(pts, closed, F)
	}
	get := func(i int) Pt {
		if closed {
			return pts[((i%n)+n)%n]
		}
		if i < 0 {
			return pts[0]
		}
		if i >= n {
			return pts[n-1]
		}
		return pts[i]
	}
	var sb strings.Builder
	sb.WriteString("M" + F(pts[0].X) + " " + F(pts[0].Y))
	segs := n - 1
	if closed {
		segs = n
	}
	for i := 0; i < segs; i++ {
		p0, p1, p2, p3 := get(i-1), get(i), get(i+1), get(i+2)
		c1 := Pt{p1.X + (p2.X-p0.X)/6, p1.Y + (p2.Y-p0.Y)/6}
		c2 := Pt{p2.X - (p3.X-p1.X)/6, p2.Y - (p3.Y-p1.Y)/6}
		sb.WriteString("C" + F(c1.X) + " " + F(c1.Y) + " " + F(c2.X) + " " + F(c2.Y) + " " + F(p2.X) + " " + F(p2.Y))
	}
	if closed {
		sb.WriteString("Z")
	}
	return sb.String()
}

// Clamp limits v to [a, b].
func Clamp(v, a, b float64) float64 { return math.Max(a, math.Min(b, v)) }

// Lerp interpolates.
func Lerp(a, b, t float64) float64 { return a + (b-a)*t }

// Smoothstep is the classic Hermite ramp.
func Smoothstep(a, b, x float64) float64 {
	t := Clamp((x-a)/(b-a), 0, 1)
	return t * t * (3 - 2*t)
}

// Mix blends two #rrggbb colours.
func Mix(a, b string, t float64) string {
	ar, ag, ab := hex(a)
	br, bg, bb := hex(b)
	m := func(x, y int) int { return int(math.Round(Lerp(float64(x), float64(y), t))) }
	return fmt.Sprintf("#%02x%02x%02x", m(ar, br), m(ag, bg), m(ab, bb))
}

func hex(s string) (int, int, int) {
	s = strings.TrimPrefix(s, "#")
	v, _ := strconv.ParseUint(s, 16, 32)
	return int(v >> 16 & 255), int(v >> 8 & 255), int(v & 255)
}

// Stops builds gradient stops from (offset, colour, opacity) triples.
func Stops(spec ...any) string {
	var sb strings.Builder
	for i := 0; i+2 < len(spec); i += 3 {
		off := spec[i].(float64)
		col := spec[i+1].(string)
		op := spec[i+2].(float64)
		a := A("offset", F(off), "stop-color", col)
		if op < 1 {
			a += A("stop-opacity", strconv.FormatFloat(op, 'f', 2, 64))
		}
		sb.WriteString("<stop" + a + "/>")
	}
	return sb.String()
}
