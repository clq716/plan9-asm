//go:build arm64 || plan9_record

package guard

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(row, bias, smooth *float32, n int, k *[23][8]uint32)

// refExpf and refGelu are yetone/magpie internal/pii/guard/kernel.go (MIT),
// with every product converted so that no compiler fuses it with a sum.
func refExpf(x float32) float32 {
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

func refGelu(x float32) float32 {
	if x != x {
		return x // int32(NaN) in refExpf is not portable
	}
	z := float32(x * 0.70710678118654752)
	a := z
	if a < 0 {
		a = -a
	}
	t := 1 / (1 + float32(0.3275911*a))
	e := float32(1.061405429*t) - 1.453152027
	e = float32(e*t) + 1.421413741
	e = float32(e*t) - 0.284496736
	e = float32(e*t) + 0.254829592
	e = 1 - float32(float32(e*t)*refExpf(-float32(a*a)))
	if z < 0 {
		e = -e
	}
	return float32(float32(0.5*x) * (1 + e))
}

func refRow(row, bias, smooth []float32) {
	for i := range row {
		row[i] = float32(refGelu(row[i]+bias[i]) * smooth[i])
	}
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

func portRun(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, row, bias, smooth []float32) {
	t.Helper()
	k := portTable()
	want := append([]float32(nil), row...)
	refRow(want, bias, smooth)
	in := append([]float32(nil), row...)
	c := rec.Case(im.Name, group, row, bias, smooth, k)
	if n := len(row); n > 0 {
		im.Fn(&row[0], &bias[0], &smooth[0], n, k)
	} else {
		p := golden.New[float32](0)
		v := *p
		im.Fn(p, p, p, 0, k)
		if !golden.Same(*p, v) {
			t.Fatalf("%s wrote with n=0", im.Name)
		}
	}
	if d := golden.Diff(row, want); d != "" {
		for i := range row {
			if !golden.Same(row[i], want[i]) {
				t.Fatalf("%s %s: %s for row=%v bias=%v smooth=%v", im.Name, group, d, in[i], bias[i], smooth[i])
			}
		}
	}
	c.Out(row)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for n := 0; n <= 264; n += 8 {
			for k := 0; k < 6; k++ {
				row, bias, smooth := golden.Place[float32](k, n), golden.Place[float32](k+1, n), golden.Place[float32](k/2, n)
				golden.FillF32(rng, row, k >= 4)
				golden.FillF32(rng, bias, k >= 4)
				golden.FillF32(rng, smooth, k >= 4)
				if k < 4 { // the range where gelu is neither 0 nor x
					lim := []float64{1, 6, 15, 20}[k]
					for i := range row {
						row[i] = float32(golden.Between(rng, -lim, lim))
						bias[i] = float32(golden.Between(rng, -0.5, 0.5))
					}
				}
				portRun(t, rec, im, fmt.Sprint("n", n), row, bias, smooth)
			}
		}
	})
}

// TestPortRange walks through the bit patterns of all float32 values with a
// constant step, plus every value around zero and around the point where expf is cut off.
func TestPortRange(t *testing.T) {
	rec := golden.Open(t, "range")
	const step = 1<<12 + 1
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		const n = 1024
		zero, one := make([]float32, n), make([]float32, n)
		for i := range one {
			one[i], zero[i] = 1, float32(math.Copysign(0, -1)) // x + -0 = x, also for x = -0
		}
		run := func(group string, at func(i int) uint32) {
			row := golden.Place[float32](0, n)
			for i := range row {
				row[i] = math.Float32frombits(at(i))
			}
			portRun(t, rec, im, group, row, zero, one)
		}
		for _, x := range []float32{0, 13.2136} { // smallest magnitudes, and where expf(-x*x/2) becomes 0
			for _, sign := range []uint32{0, 1 << 31} {
				run("cut", func(i int) uint32 { return max(math.Float32bits(x), n/2) - n/2 + uint32(i) | sign })
			}
		}
		for base := uint64(0); base < 1<<32; base += n * step {
			run(fmt.Sprint("top", base>>27), func(i int) uint32 { return uint32(base + uint64(i)*step) })
		}
	})
}

func BenchmarkPort(b *testing.B) {
	k := portTable()
	for _, n := range []int{8, 32, 128, 1024, 16384} {
		// row is overwritten with a value of the same kind: gelu(x)*smooth
		// stays between 0.5 and 3, so no call sees subnormals or zeros.
		row, bias, smooth := make([]float32, n), make([]float32, n), make([]float32, n)
		rng := golden.NewRand(1)
		for i := range row {
			row[i], bias[i] = float32(golden.Between(rng, 0, 2)), float32(golden.Between(rng, 1, 2))
			smooth[i] = float32(golden.Between(rng, 0.4, 0.6))
		}
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 4*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&row[0], &bias[0], &smooth[0], n, k)
			}
		})
		golden.Ref(b, "go", label, 4*n, func(N int) {
			for i := 0; i < N; i++ {
				refRow(row, bias, smooth)
			}
		})
	}
}
