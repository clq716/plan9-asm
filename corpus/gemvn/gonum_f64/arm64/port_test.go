//go:build arm64 || plan9_record

package f64

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(m, n uintptr, alpha float64, a []float64, lda uintptr, x []float64, incX uintptr, beta float64, y []float64, incY uintptr)

// portAt returns the position of element i of n in a vector with the given stride.
func portAt(i, n, inc int) int {
	if inc < 0 {
		return (i - n + 1) * inc
	}
	return i * inc
}

func portLen(n, inc int) int {
	if n == 0 {
		return 0
	}
	return (n-1)*max(inc, -inc) + 1
}

// refRow returns beta*y + alpha*sum(a[j]*x[j]) and an error bound. The sum is
// compensated (Ogita, Rump, Oishi: Dot2), that is as if computed with twice the precision.
func refRow(alpha float64, a, x []float64, incX int, beta, y float64) (want, bound float64) {
	if beta == 0 {
		y = 0
	}
	var s, e, abs, plain float64
	for j, v := range a {
		w := x[portAt(j, len(a), incX)]
		p := v * w
		r := math.FMA(v, w, -p)
		t := s + p
		z := t - s
		e += (s - (t - z)) + (p - z) + r
		s = t
		abs += math.Abs(p)
		plain += p
	}
	if s += e; plain-plain != 0 { // not finite
		s = plain
	}
	p, q := alpha*s, beta*y
	return p + q, 2*float64(len(a)+4)*0x1p-53*(math.Abs(alpha)*abs+math.Abs(q)) + 0x1p-1060
}

// portCall runs one case. special says which of a, x, y, alpha and beta hold a NaN or an infinity.
func portCall(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], rng *rand.Rand, m, n, k, incX, incY int, alpha, beta float64, special int) {
	lda := n + k%3
	if rec == nil {
		lda += rng.IntN(20)
	}
	size := 0
	if m > 0 && n > 0 {
		size = (m-1)*lda + n
	}
	a, x, y := golden.Place[float64](k, size), golden.Place[float64](k+1, portLen(n, incX)), golden.Place[float64](k, portLen(m, incY))
	for _, s := range [][]float64{a, x, y} {
		golden.FillF64(rng, s, false)
	}
	bad := []float64{math.NaN(), math.Inf(1), math.Inf(-1)}[rng.IntN(3)]
	switch special {
	case 1:
		a[rng.IntN(m)*lda+rng.IntN(n)] = bad
	case 2:
		x[portAt(rng.IntN(n), n, incX)] = bad
	case 3:
		y[portAt(rng.IntN(m), m, incY)] = bad
	case 4:
		alpha = bad
	case 5:
		beta = bad
	}
	want := append([]float64(nil), y...)
	bound := make([]float64, len(y))
	for i := 0; i < m && n > 0; i++ {
		p := portAt(i, m, incY)
		want[p], bound[p] = refRow(alpha, a[i*lda:i*lda+n], x, incX, beta, y[p])
	}
	var c *golden.Case
	if rec != nil {
		c = rec.Case(im.Name, fmt.Sprint("n", n), m, n, alpha, a, lda, x, incX, beta, append([]float64(nil), y...), incY)
	}
	im.Fn(uintptr(m), uintptr(n), alpha, a, uintptr(lda), x, uintptr(incX), beta, y, uintptr(incY))
	worst := 0.0
	for i, w := range want {
		switch d := math.Abs(y[i] - w); {
		case golden.Same(y[i], w):
		case d <= bound[i]:
			worst = max(worst, d/bound[i])
		default:
			t.Fatalf("%s m=%d n=%d incX=%d incY=%d alpha=%v beta=%v special=%d: y[%d] = %v, want %v, bound %.3g", im.Name, m, n, incX, incY, alpha, beta, special, i, y[i], w, bound[i])
		}
	}
	if rec != nil {
		c.Near(worst, 0, 1)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		incs := []int{1, 1, 2, -1, 3, 1, -2}
		k := 0
		for _, n := range golden.Lens(24, 31, 32, 33, 47, 64, 65) {
			for m := 0; m < 12; m++ {
				for _, incX := range []int{1, incs[k%len(incs)]} {
					alpha, beta := golden.Between(rng, -2, 2), golden.Between(rng, -2, 2)
					switch k % 7 {
					case 1:
						beta = 0
					case 2:
						beta = 1
					case 3:
						beta = math.Copysign(0, -1)
					case 4:
						alpha = 0
					}
					portCall(t, rec, im, rng, m, n, k, incX, incs[(k/2)%len(incs)], alpha, beta, 0)
					k++
				}
			}
		}
		for i := 0; i < 80; i++ {
			alpha, beta := golden.Between(rng, 1, 2), golden.Between(rng, 1, 2)
			switch i % 8 {
			case 6:
				alpha = 0
			case 7:
				beta = 0
			}
			portCall(t, rec, im, rng, 1+rng.IntN(9), 1+rng.IntN(40), i, incs[rng.IntN(len(incs))], incs[rng.IntN(len(incs))], alpha, beta, 1+i%5)
		}
	})
}

// TestPortShapes takes larger matrices, strides and gaps between the rows.
func TestPortShapes(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(3)
		for i := 0; i < 1500; i++ {
			alpha, beta := golden.Between(rng, -2, 2), golden.Between(rng, -2, 2)
			if i%4 == 1 {
				beta = []float64{0, math.Copysign(0, -1), 1, -1}[rng.IntN(4)]
			}
			if i%5 == 1 {
				alpha = []float64{0, 1, -1, 1e200, 1e-200}[rng.IntN(5)]
			}
			incs := []int{1, 1, 1 + rng.IntN(9), -1 - rng.IntN(5)}
			portCall(t, nil, im, rng, 1+rng.IntN(40), 1+rng.IntN(150), 30+rng.IntN(60), incs[rng.IntN(4)], incs[rng.IntN(4)], alpha, beta, max(0, rng.IntN(20)-14))
		}
	})
}

// TestPortZero checks the sign of a zero result: with beta == 0 it is that of
// beta*0 + alpha*sum, where the sum starts from +0, and a NaN in y has no influence.
func TestPortZero(t *testing.T) {
	neg := math.Copysign(0, -1)
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for i := range 7 * 2 * 2 * 3 {
			m, incX, beta, v := 1+i%7, 1+i/7%2, []float64{0, neg}[i/14%2], []float64{0, neg, 3}[i/28]
			a, x, y := golden.Buf[float64](2*m), golden.Buf[float64](2*incX), golden.Buf[float64](m)
			for i := range a {
				a[i] = v
			}
			for i := range x {
				x[i] = 1
			}
			for i := range y {
				y[i] = math.NaN()
			}
			im.Fn(uintptr(m), 2, 1, a, 2, x, uintptr(incX), beta, y, 1)
			for i, got := range y {
				if want := beta*0 + (0 + v + v); !golden.Same(got, want) {
					t.Fatalf("%s m=%d incX=%d beta=%v a=%v: y[%d] = %v, want %v", im.Name, m, incX, beta, v, i, got, want)
				}
			}
		}
	})
}

// portBlock returns a matrix whose part from [1][1] on is A, with the vectors y and x in
// row 0 and column 0 (or the other way around), as LAPACK routines have them.
func portBlock(rng *rand.Rand, k, m, n int) (all []float64, lda int, y, x []float64, incY, incX int) {
	lda = max(m, n) + 1 + k%3
	all = golden.Place[float64](k, (max(m, n)+1)*lda)
	golden.FillF64(rng, all, false)
	if k%4 < 2 {
		return all, lda, all[lda:], all[1:], lda, 1
	}
	return all, lda, all[1:], all[lda:], 1, lda
}

func TestPortMatrix(t *testing.T) {
	rec := golden.Open(t, "matrix")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(4)
		for i := range 160 {
			m, n, beta := 1+rng.IntN(12), 1+i%40, float64(i%5)/2
			all, lda, y, x, incY, incX := portBlock(rng, i, m, n)
			a := all[lda+1:]
			before := append([]float64(nil), all...)
			want, bound := append([]float64(nil), all...), make([]float64, len(all))
			for r := range m {
				p := (r + 1) * incY // y starts at [1][0] or [0][1]
				want[p], bound[p] = refRow(1.1, a[r*lda:r*lda+n], x, incX, beta, all[p])
			}
			c := rec.Case(im.Name, "matrix", m, n, before, lda, incX, beta, incY)
			im.Fn(uintptr(m), uintptr(n), 1.1, a, uintptr(lda), x, uintptr(incX), beta, y, uintptr(incY))
			worst := 0.0
			for j, w := range want {
				d := math.Abs(all[j] - w)
				if d > bound[j] {
					t.Fatalf("%s m=%d n=%d incX=%d incY=%d beta=%v: [%d] = %v, want %v", im.Name, m, n, incX, incY, beta, j, all[j], w)
				}
				if d > 0 {
					worst = max(worst, d/bound[j])
				}
			}
			c.Near(worst, 0, 1)
		}
	})
}

func portGo(m, n int, alpha float64, a []float64, lda int, x []float64, incX int, beta float64, y []float64, incY int) {
	for i := 0; i < m; i++ {
		row := a[i*lda : i*lda+n]
		var s float64
		if incX == 1 {
			x := x[:len(row)]
			for j, v := range row {
				s += v * x[j]
			}
		} else {
			p := portAt(0, n, incX)
			for _, v := range row {
				s += v * x[p]
				p += incX
			}
		}
		p := portAt(i, m, incY)
		y[p] = beta*y[p] + alpha*s
	}
}

func BenchmarkPort(b *testing.B) {
	for _, s := range []struct{ m, n, inc int }{{3, 3, 1}, {8, 8, 1}, {5, 128, 1}, {40, 40, 1}, {40, 40, 2}, {200, 200, 1}} {
		a, x, y := make([]float64, s.m*s.n), make([]float64, s.n*s.inc), make([]float64, s.m*s.inc)
		rng := golden.NewRand(1)
		golden.FillF64(rng, a, false)
		golden.FillF64(rng, x, false)
		label := fmt.Sprintf("%dx%d_inc=%d", s.m, s.n, s.inc)
		golden.Bench(b, impls, label, 8*len(a), func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(uintptr(s.m), uintptr(s.n), 0.5, a, uintptr(s.n), x, uintptr(s.inc), 0.5, y, uintptr(s.inc))
			}
		})
		golden.Ref(b, "go", label, 8*len(a), func(N int) {
			for i := 0; i < N; i++ {
				portGo(s.m, s.n, 0.5, a, s.n, x, s.inc, 0.5, y, s.inc)
			}
		})
	}
}
