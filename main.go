package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/alpineflow/alpineflow/internal/landscape"
	"github.com/alpineflow/alpineflow/internal/svg"
)

func main() {
	cfg := landscape.Default()
	var out, static, validate string
	flag.IntVar(&cfg.Width, "width", cfg.Width, "image width in pixels")
	flag.IntVar(&cfg.Height, "height", cfg.Height, "image height in pixels")
	flag.Int64Var(&cfg.Seed, "seed", cfg.Seed, "random seed")
	flag.Float64Var(&cfg.Forest, "forest", cfg.Forest, "forest density (0.2-2)")
	flag.Float64Var(&cfg.Mountain, "mountains", cfg.Mountain, "mountain density (0.3-2)")
	flag.Float64Var(&cfg.Snow, "snow", cfg.Snow, "snow intensity (0-2)")
	flag.Float64Var(&cfg.Wildlife, "wildlife", cfg.Wildlife, "wildlife density (0-2)")
	flag.Float64Var(&cfg.Animation, "animation", cfg.Animation, "animation intensity (0.2-2)")
	flag.StringVar(&out, "output", "assets/alpineflow.svg", "animated SVG output path")
	flag.StringVar(&static, "static", "", "also write a static fallback SVG to this path (default: <output>-static.svg)")
	flag.StringVar(&validate, "validate", "", "validate an existing SVG file and exit")
	flag.Parse()

	if validate != "" {
		data, err := os.ReadFile(validate)
		check(err)
		check(svg.Validate(data))
		fmt.Printf("%s: OK (%d bytes)\n", validate, len(data))
		return
	}
	if static == "" {
		ext := filepath.Ext(out)
		static = out[:len(out)-len(ext)] + "-static" + ext
	}
	for _, job := range []struct {
		path   string
		static bool
	}{{out, false}, {static, true}} {
		c := cfg
		c.Static = job.static
		data, err := landscape.Generate(c)
		check(err)
		check(svg.Validate([]byte(data)))
		check(os.MkdirAll(filepath.Dir(job.path), 0o755))
		check(os.WriteFile(job.path, []byte(data), 0o644))
		fmt.Printf("wrote %s (%d bytes)\n", job.path, len(data))
	}
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "alpineflow:", err)
		os.Exit(1)
	}
}
