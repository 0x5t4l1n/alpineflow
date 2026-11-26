package landscape

import (
	"strings"
	"testing"

	"github.com/alpineflow/alpineflow/internal/svg"
)

func gen(t *testing.T, c Config) string {
	t.Helper()
	out, err := Generate(c)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestDeterministic(t *testing.T) {
	c := Default()
	if gen(t, c) != gen(t, c) {
		t.Fatal("same seed produced different output")
	}
	d := c
	d.Seed = 7
	if gen(t, c) == gen(t, d) {
		t.Fatal("different seeds produced identical output")
	}
}

func TestValidAndSmall(t *testing.T) {
	out := gen(t, Default())
	if err := svg.Validate([]byte(out)); err != nil {
		t.Fatal(err)
	}
	if len(out) > 1<<20 {
		t.Fatalf("animated SVG is %d bytes, want < 1 MiB", len(out))
	}
	for _, want := range []string{"<animateTransform", "<animateMotion", "<animate ", `viewBox="0 0 1920 1080"`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestStaticHasNoAnimation(t *testing.T) {
	c := Default()
	c.Static = true
	out := gen(t, c)
	if err := svg.Validate([]byte(out)); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"<animate", "<set "} {
		if strings.Contains(out, bad) {
			t.Errorf("static output contains %q", bad)
		}
	}
}

func TestResolutions(t *testing.T) {
	for _, sz := range [][2]int{{1280, 720}, {3840, 2160}, {3440, 1440}, {1000, 1000}} {
		c := Default()
		c.Width, c.Height = sz[0], sz[1]
		out := gen(t, c)
		if err := svg.Validate([]byte(out)); err != nil {
			t.Fatalf("%v: %v", sz, err)
		}
	}
}

func TestKnobs(t *testing.T) {
	c := Default()
	c.Snow, c.Wildlife, c.Forest, c.Mountain, c.Animation = 0, 0, 0.3, 0.5, 0.4
	if err := svg.Validate([]byte(gen(t, c))); err != nil {
		t.Fatal(err)
	}
	c.Snow, c.Wildlife, c.Forest, c.Mountain, c.Animation = 2, 2, 2, 2, 2
	if err := svg.Validate([]byte(gen(t, c))); err != nil {
		t.Fatal(err)
	}
}

func TestBadSize(t *testing.T) {
	c := Default()
	c.Width = 10
	if _, err := Generate(c); err == nil {
		t.Fatal("expected error")
	}
}
