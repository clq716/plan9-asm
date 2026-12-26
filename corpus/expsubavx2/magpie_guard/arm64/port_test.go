//go:build arm64 || plan9_record

package guard

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(p *float32, n int, mx float32, k *[23][8]uint32)

// refExpf is expf of yetone/magpie internal/pii/guard/kernel.go (MIT), with every
// product converted so that no compiler fuses it with a sum.
func refExpf(x float32) float32 {
	if x != x {
		return x // int32(NaN) is not portable
	}
	if x < -87.3 {
		return 0
	}
	if x > 88.7 {
		return float32(math.Inf(1))
	}
	n := float32(math.Floor(float64(float32(x*1.44269504088896341) + 0.5)))
	x -= float32(n * 0.693359375)
	x -= float32(n * -2.12194440e-4)
	z := float32(x * x)
	y := float32(1.9875691500e-4*x) + 1.3981999507e-3
	y = float32(y*x) + 8.3334519073e-3
	y = float32(y*x) + 4.1665795894e-2
	y = float32(y*x) + 1.6666665459e-1
	y = float32(y*x) + 5.0000001201e-1
	y = float32(y*z) + x + 1
	return math.Float32frombits(math.Float32bits(y) + uint32(int32(n))<<23)
}

// portTable is the upstream table avxK.
func portTable() *[23][8]uint32 {
	f := math.Float32bits
	k := golden.New[[23][8]uint32](0)
	for i, v := range [23]uint32{
		f(1.44269504088896341), f(0.5), f(0.693359375), f(-2.12194440e-4),
		f(1.9875691500e-4), f(1.3981999507e-3), f(8.3334519073e-3), f(4.1665795894e-2), f(1.6666665459e-1), f(5.0000001201e-1),
		f(1), f(-87.3), f(88.7), 0x7f800000, 0x80000000,
		f(0.70710678118654752), f(0.3275911),
		f(1.061405429), f(1.453152027), f(1.421413741), f(0.284496736), f(0.254829592),
		0x7fffffff,
	} {
		for j := range k[i] {
			k[i][j] = v
		}
	}
	return k
}

func portRun(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, p []float32, mx float32) {
	t.Helper()
	k := portTable()
	want := make([]float32, len(p))
	for i, v := range p {
		want[i] = refExpf(v - mx)
	}
	in := append([]float32(nil), p...)
	c := rec.Case(im.Name, group, p, mx, k)
	if len(p) > 0 {
		im.Fn(&p[0], len(p), mx, k)
	} else {
		q := golden.New[float32](0)
		v := *q
		if im.Fn(q, 0, mx, k); !golden.Same(*q, v) {
			t.Fatalf("%s wrote with n=0", im.Name)
		}
	}
	for i := range p {
		if !golden.Same(p[i], want[i]) {
			t.Fatalf("%s %s: expf(%v-%v) = %v want %v at %d", im.Name, group, in[i], mx, p[i], want[i], i)
		}
	}
	c.Out(p)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for n := 0; n <= 200; n += 8 {
			for k := 0; k < 6; k++ {
				p := golden.Place[float32](k, n)
				mx := float32(golden.Between(rng, -4, 4))
				golden.FillF32(rng, p, true)
				if k < 4 {
					lim := []float64{1, 30, 90, 100}[k]
					for i := range p {
						p[i] = float32(golden.Between(rng, -lim, lim))
					}
				}
				portRun(t, rec, im, fmt.Sprint("n", n), p, mx)
			}
			// the maximum of the input is not finite
			for k, mx := range []float32{float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.NaN()), math.MaxFloat32} {
				p := golden.Place[float32](k, n)
				golden.FillF32(rng, p, true)
				portRun(t, rec, im, fmt.Sprint("n", n), p, mx)
			}
		}
	})
}

// TestPortRange walks through the bit patterns of all float32 values with a
// constant step, plus the neighbours of the limits and of zero.
func TestPortRange(t *testing.T) {
	rec := golden.Open(t, "range")
	const step = 1<<14 + 1
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		run := func(group string, at func(i int) uint32) {
			p := golden.Place[float32](0, 1024)
			for i := range p {
				p[i] = math.Float32frombits(at(i))
			}
			portRun(t, rec, im, group, p, 0)
		}
		for _, x := range []float32{0, 87.3, 88.7, 87.33655, 0.34657359} {
			for _, sign := range []uint32{0, 1 << 31} {
				run("near", func(i int) uint32 { return max(math.Float32bits(x), 512) - 512 + uint32(i) | sign })
			}
		}
		for base := uint64(0); base < 1<<32; base += 1024 * step {
			run(fmt.Sprint("top", base>>27), func(i int) uint32 { return uint32(base + uint64(i)*step) })
		}
	})
}

func BenchmarkPort(b *testing.B) {
	k := portTable()
	for _, n := range []int{8, 32, 128, 1024, 16384} {
		// p is overwritten; exp(p-mx) with mx = 1 stays between 0.3 and 1.
		p := make([]float32, n)
		rng := golden.NewRand(1)
		for i := range p {
			p[i] = float32(golden.Between(rng, -20, 1))
		}
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 4*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&p[0], n, 1, k)
			}
		})
		golden.Ref(b, "go", label, 4*n, func(N int) {
			for i := 0; i < N; i++ {
				for j, v := range p {
					p[j] = refExpf(v - 1)
				}
			}
		})
	}
}
