# AlpineFlow

A deterministic generator, written in pure Go (standard library only), for a continuously animated SVG landscape to embed in a GitHub profile README. It is a decorative image, not a game, website or app.

West: snowfall, frosted pines, cool light. East: sunlit green forest, sun rays, leaves, pollen and butterflies. Centre: a river that descends from the mountains through small waterfalls with mist, reflections and mossy rocks. In front: deer, fawns and rabbits, swaying grass, ferns, wildflowers and fireflies. All animation is native SVG SMIL, with no JavaScript, external files or `foreignObject`.

```html
<p align="center">
  <img src="./assets/alpineflow.svg" width="100%" alt="AlpineFlow"/>
</p>
```

## Usage

```bash
go run . --width 1920 --height 1080 --seed 42 --output assets/alpineflow.svg
```

This also writes `assets/alpineflow-static.svg`, a still fallback.

| Flag | Default | Meaning |
|------|---------|---------|
| `--width`, `--height` | 1920, 1080 | Size in px (4K, ultrawide work; extra width adds more scenery) |
| `--seed` | 42 | Same seed, same artwork |
| `--forest` | 1 | Forest density (0.2–2) |
| `--mountains` | 1 | Mountain density (0.3–2) |
| `--snow` | 1 | Snow intensity (0 disables) |
| `--wildlife` | 1 | Wildlife density (0 disables) |
| `--animation` | 1 | Animation intensity (speed and amplitude) |
| `--output` | `assets/alpineflow.svg` | Output path |
| `--static` | `<output>-static.svg` | Static fallback path |
| `--validate FILE` | | Validate an existing SVG and exit |

`make all` runs fmt, vet, tests, generation and validation.

## Layout

`internal/svg` (helpers, RNG, validator), `animation` (SMIL helpers), `mountains`, `forest`, `water`, `weather`, `wildlife`, `landscape` (composition).

## GitHub Actions

- `ci.yml`: format check, vet, tests, generate and validate.
- `generate.yml`: manual, daily and on-source-change; regenerates and commits `assets/` only if content changed.

The workflows only generate the file; the animation runs in the viewer's browser.

## License

MIT
