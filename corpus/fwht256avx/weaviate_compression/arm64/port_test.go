//go:build arm64 || plan9_record

package compression

import (
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(x *float32)

const (
	portN     = 256
	portScale = 1.0 / 16
)

// refFWHT is the definition by recursion on the lower strides.
func refFWHT(x []float32) []float32 {
	if len(x) == 1 {
		return []float32{x[0] * portScale}
	}
	h := len(x) / 2
	a, b := refFWHT(x[:h]), refFWHT(x[h:])
	y := make([]float32, 2*h)
	for i := range a {
		y[i], y[i+h] = a[i]+b[i], a[i]-b[i]
	}
	return y
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(group string, x []float32) {
			t.Helper()
			want := refFWHT(x)
			c := rec.Case(im.Name, group, x)
			im.Fn(&x[0])
			if d := golden.Diff(x, want); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(x)
		}
		for k := 0; k < 300; k++ {
			x := golden.Place[float32](k, portN)
			golden.FillF32(rng, x, false)
			group := "random"
			switch k % 5 {
			case 1: // different magnitudes show the order of the additions
				group = "scaled"
				for i := range x {
					x[i] *= float32(uint32(1) << rng.IntN(31))
				}
			case 2: // the product with the scale is subnormal and is rounded first
				group = "subnormal"
				for i := range x {
					x[i] *= 1e-38
				}
			case 3: // few special values, otherwise everything becomes NaN
				group = "special"
				y := make([]float32, 1+k%2)
				golden.FillF32(rng, y, true)
				for _, v := range y {
					x[rng.IntN(portN)] = v
				}
			case 4:
				group = "zeros"
				for i := range x {
					x[i] *= 0
				}
			}
			check(group, x)
		}
		for i := 0; i < portN; i++ {
			x := golden.Place[float32](i, portN)
			clear(x)
			x[i] = 3
			check("impulse", x)
		}
	})
}

// portGo is the usual scalar loop with two strides per pass.
func portGo(p *[portN]float32) {
	for i := range p {
		p[i] *= portScale
	}
	for h := 1; h < portN; h *= 4 {
		if 2*h == portN {
			for i := 0; i < h; i++ {
				p[i], p[i+h] = p[i]+p[i+h], p[i]-p[i+h]
			}
			break
		}
		for i := 0; i < portN; i += 4 * h {
			a, b, c, d := p[i:i+h], p[i+h:i+2*h], p[i+2*h:i+3*h], p[i+3*h:i+4*h]
			b, c, d = b[:len(a)], c[:len(a)], d[:len(a)]
			for j := range a {
				s, t, u, v := a[j]+b[j], a[j]-b[j], c[j]+d[j], c[j]-d[j]
				a[j], b[j], c[j], d[j] = s+u, t+v, s-u, t-v
			}
		}
	}
}

func BenchmarkPort(b *testing.B) {
	var x [16][portN]float32 // rotated, so that no call waits for the stores of the previous one
	rng := golden.NewRand(1)
	for i := range x {
		for j := range x[i] {
			x[i][j] = float32(golden.Between(rng, -1, 1))
		}
	}
	const label = "n=256"
	golden.Bench(b, impls, label, 4*portN, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x[i&15][0])
		}
	})
	golden.Ref(b, "go", label, 4*portN, func(N int) {
		for i := 0; i < N; i++ {
			portGo(&x[i&15])
		}
	})
	if portOther != nil {
		golden.Ref(b, "asm:other", label, 4*portN, func(N int) {
			for i := 0; i < N; i++ {
				portOther(&x[i&15][0])
			}
		})
	}
}
