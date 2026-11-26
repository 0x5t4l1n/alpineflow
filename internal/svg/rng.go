package svg

import (
	"hash/fnv"
	"math"
)

// RNG is a small deterministic splitmix64 generator. Its output is fixed
// for a given seed on every platform and Go version.
type RNG struct{ s uint64 }

// NewRNG seeds a generator.
func NewRNG(seed uint64) *RNG { return &RNG{s: seed*0x9E3779B97F4A7C15 + 0x2545F4914F6CDD1D} }

// U64 returns the next raw value.
func (r *RNG) U64() uint64 {
	r.s += 0x9E3779B97F4A7C15
	z := r.s
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// F returns a float in [0,1).
func (r *RNG) F() float64 { return float64(r.U64()>>11) / (1 << 53) }

// R returns a float in [a,b).
func (r *RNG) R(a, b float64) float64 { return a + (b-a)*r.F() }

// Int returns an int in [0,n).
func (r *RNG) Int(n int) int {
	if n <= 0 {
		return 0
	}
	return int(r.U64() % uint64(n))
}

// Pick returns a random element.
func Pick[T any](r *RNG, xs []T) T { return xs[r.Int(len(xs))] }

// Norm returns an approximately normal value (mean 0, sd ~0.5).
func (r *RNG) Norm() float64 { return (r.F() + r.F() + r.F() + r.F() - 2) / 2 }

// Noise is 1D smooth value noise.
type Noise struct{ seed uint64 }

// NewNoise creates a noise source.
func NewNoise(seed uint64) Noise { return Noise{seed*0x9E3779B97F4A7C15 + 17} }

func (n Noise) at(i int64) float64 {
	z := uint64(i)*0xBF58476D1CE4E5B9 + n.seed
	z = (z ^ (z >> 30)) * 0x94D049BB133111EB
	z = (z ^ (z >> 27)) * 0xBF58476D1CE4E5B9
	z ^= z >> 31
	return float64(z>>11) / (1 << 53)
}

// At returns smooth noise in [0,1].
func (n Noise) At(x float64) float64 {
	i := math.Floor(x)
	f := x - i
	f = f * f * (3 - 2*f)
	return Lerp(n.at(int64(i)), n.at(int64(i)+1), f)
}

// FBM returns fractal noise in [0,1].
func (n Noise) FBM(x float64, octaves int) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for o := 0; o < octaves; o++ {
		sum += amp * n.At(x)
		norm += amp
		x *= 2.03
		x += 11.7
		amp *= 0.5
	}
	return sum / norm
}

// Ridged returns ridged noise in [0,1] (sharp crests).
func (n Noise) Ridged(x float64, octaves int) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for o := 0; o < octaves; o++ {
		v := 1 - math.Abs(2*n.At(x)-1)
		sum += amp * v * v
		norm += amp
		x *= 2.1
		x += 5.3
		amp *= 0.5
	}
	return sum / norm
}

func hashLabel(s string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(s))
	return h.Sum64()
}
