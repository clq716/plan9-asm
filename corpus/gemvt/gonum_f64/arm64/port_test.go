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

// refGemvT adds the rows to beta*y in their order, without fused operations.
func refGemvT(m, n int, alpha float64, a []float64, lda int, x []float64, incX int, beta float64, y []float64, incY int) {
	if m == 0 {
		return
	}
	for j := 0; j < n; j++ {
		p := portAt(j, n, incY)
		s := 0.0
		if beta != 0 {
			s = float64(beta * y[p])
		}
		for i := 0; i < m; i++ {
			f := float64(alpha * x[portAt(i, m, incX)])
			s += float64(f * a[i*lda+j])
		}
		y[p] = s
	}
}

func portCall(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], rng *rand.Rand, m, n, k, incX, incY int, alpha, beta float64, special bool) {
	lda := n + k%3
	if k >= 30 && rec == nil {
		lda += rng.IntN(20)
	}
	size := 0
	if m > 0 && n > 0 {
		size = (m-1)*lda + n
	}
	a, x, y := golden.Place[float64](k, size), golden.Place[float64](k+1, portLen(m, incX)), golden.Place[float64](k, portLen(n, incY))
	golden.FillF64(rng, a, special && k%3 == 0)
	golden.FillF64(rng, x, special && k%3 == 1)
	golden.FillF64(rng, y, special && k%3 == 2)
	want := append([]float64(nil), y...)
	refGemvT(m, n, alpha, a, lda, x, incX, beta, want, incY)
	var c *golden.Case
	if rec != nil {
		c = rec.Case(im.Name, fmt.Sprint("n", n), m, n, alpha, a, lda, x, incX, beta, y, incY)
	}
	im.Fn(uintptr(m), uintptr(n), alpha, a, uintptr(lda), x, uintptr(incX), beta, y, uintptr(incY))
	if d := golden.Diff(y, want); d != "" {
		t.Fatalf("%s m=%d n=%d incX=%d incY=%d alpha=%v beta=%v: %s", im.Name, m, n, incX, incY, alpha, beta, d)
	}
	if rec != nil {
		c.Out(y)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	neg := math.Copysign(0, -1)
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		incs := []int{1, 1, 2, -1, 3, 1, -2}
		k := 0
		for _, n := range golden.Lens(25, 31, 32, 33, 47, 48, 49, 64, 65) {
			for m := 0; m < 12; m++ {
				for _, incY := range []int{1, incs[k%len(incs)]} {
					alpha, beta := golden.Between(rng, -2, 2), golden.Between(rng, -2, 2)
					switch k % 7 {
					case 1:
						beta = 0
					case 2:
						beta = 1
					case 3:
						beta = neg
					case 4:
						alpha = 0
					case 5:
						beta = math.Inf(1)
					}
					portCall(t, rec, im, rng, m, n, k, incs[(k/2)%len(incs)], incY, alpha, beta, k%5 == 0)
					k++
				}
			}
		}
	})
}

// TestPortShapes takes larger matrices, strides and gaps between the rows, and special values of alpha and beta.
func TestPortShapes(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(3)
		for i := 0; i < 1500; i++ {
			alpha, beta := golden.Between(rng, -2, 2), golden.Between(rng, -2, 2)
			if i%3 == 1 {
				alpha = []float64{0, 1, -1, 1e300, 1e-300, math.Inf(-1), math.NaN()}[rng.IntN(7)]
			}
			if i%4 == 1 { // a NaN is a separate test
				beta = []float64{0, math.Copysign(0, -1), 1, -1, 1e300, 1e-300, math.Inf(-1)}[rng.IntN(7)]
			}
			portShape(t, im, rng, i, alpha, beta)
		}
	})
}

func portShape(t *testing.T, im golden.Impl[portFn], rng *rand.Rand, i int, alpha, beta float64) {
	incs := []int{1, 1, 1 + rng.IntN(9), -1 - rng.IntN(5)}
	portCall(t, nil, im, rng, 1+rng.IntN(40), 1+rng.IntN(150), 30+rng.IntN(60), incs[rng.IntN(4)], incs[rng.IntN(4)], alpha, beta, i%5 == 0)
}

// TestPortZero needs the sign of a zero: with beta == 0 the sum starts from +0, also for beta = -0.
func TestPortZero(t *testing.T) {
	neg := math.Copysign(0, -1)
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for i := range 20 * 2 * 2 {
			n, incY, beta := 1+i%20, 1+i/20%2, []float64{0, neg}[i/40]
			a, y := golden.Buf[float64](n), golden.Buf[float64](n*incY)
			for j := range a {
				a[j] = neg
			}
			for j := range y {
				y[j] = math.NaN()
			}
			im.Fn(1, uintptr(n), 1, a, uintptr(n), []float64{1}, 1, beta, y, uintptr(incY))
			for j := range a {
				if !golden.Same(y[j*incY], 0) {
					t.Fatalf("%s n=%d incY=%d beta=%v: y[%d] = %v, want 0", im.Name, n, incY, beta, j, y[j*incY])
				}
			}
		}
	})
}

// portBlock returns a matrix whose part from [1][1] on is A, with the vectors x and y in
// row 0 and column 0 (or the other way around), as LAPACK routines have them.
func portBlock(rng *rand.Rand, k, m, n int) (all []float64, lda int, x, y []float64, incX, incY int) {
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
			all, lda, x, y, incX, incY := portBlock(rng, i, m, n)
			a := all[lda+1:]
			before := append([]float64(nil), all...)
			want := append([]float64(nil), all...)
			refGemvT(m, n, 1.1, a, lda, x, incX, beta, want[incY:], incY) // y starts at [0][1] or [1][0]
			c := rec.Case(im.Name, "matrix", m, n, before, lda, incX, beta, incY)
			im.Fn(uintptr(m), uintptr(n), 1.1, a, uintptr(lda), x, uintptr(incX), beta, y, uintptr(incY))
			if d := golden.Diff(all, want); d != "" {
				t.Fatalf("%s m=%d n=%d incX=%d incY=%d beta=%v: %s", im.Name, m, n, incX, incY, beta, d)
			}
			c.Out(all)
		}
	})
}

func portGo(m, n int, alpha float64, a []float64, lda int, x []float64, incX int, beta float64, y []float64, incY int) {
	for j := 0; j < n; j++ {
		y[j*incY] *= beta
	}
	for i := 0; i < m; i++ {
		f, row := alpha*x[i*incX], a[i*lda:i*lda+n]
		if incY == 1 {
			y := y[:len(row)]
			for j, v := range row {
				y[j] += f * v
			}
			continue
		}
		for j, v := range row {
			y[j*incY] += f * v
		}
	}
}

func BenchmarkPort(b *testing.B) {
	for _, s := range []struct{ m, n, inc int }{{3, 3, 1}, {8, 8, 1}, {5, 128, 1}, {40, 40, 1}, {40, 40, 2}, {200, 200, 1}} {
		a, x, y := make([]float64, s.m*s.n), make([]float64, s.m*s.inc), make([]float64, s.n*s.inc)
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
