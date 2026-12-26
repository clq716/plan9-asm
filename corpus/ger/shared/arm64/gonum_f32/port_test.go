//go:build arm64 || plan9_record

package f32

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(m, n uintptr, alpha float32, x []float32, incX uintptr, y []float32, incY uintptr, a []float32, lda uintptr)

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

// refGer rounds alpha*x[i], its product with y[j] and the sum separately.
func refGer(m, n int, alpha float32, x []float32, incX int, y []float32, incY int, a []float32, lda int) {
	for i := 0; i < m; i++ {
		f := float32(alpha * x[portAt(i, m, incX)])
		for j := 0; j < n; j++ {
			a[i*lda+j] += float32(f * y[portAt(j, n, incY)])
		}
	}
}

// portCall checks one call; rec is nil for strides that the original does not support.
func portCall(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], rng *rand.Rand, m, n, k, incX, incY int, alpha float32, special bool) {
	lda := n + k%3
	if k >= 30 && rec == nil {
		lda += rng.IntN(20)
	}
	size := 0
	if m > 0 && n > 0 {
		size = (m-1)*lda + n
	}
	a, x, y := golden.Place[float32](k, size), golden.Place[float32](k+1, portLen(m, incX)), golden.Place[float32](k, portLen(n, incY))
	golden.FillF32(rng, a, special && k%3 == 0)
	golden.FillF32(rng, x, special && k%3 == 1)
	golden.FillF32(rng, y, special && k%3 == 2)
	want := append([]float32(nil), a...)
	refGer(m, n, alpha, x, incX, y, incY, want, lda)
	var c *golden.Case
	if rec != nil {
		c = rec.Case(im.Name, fmt.Sprint("n", n), m, n, alpha, x, incX, y, incY, a, lda)
	}
	im.Fn(uintptr(m), uintptr(n), alpha, x, uintptr(incX), y, uintptr(incY), a, uintptr(lda))
	if d := golden.Diff(a, want); d != "" {
		t.Fatalf("%s m=%d n=%d incX=%d incY=%d alpha=%v: %s", im.Name, m, n, incX, incY, alpha, d)
	}
	if rec != nil {
		c.Out(a)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		incs := []int{1, 1, 2, 1, 3}
		k := 0
		for _, n := range golden.Lens(34, 47, 48, 49, 65, 97) {
			for m := 0; m < 10; m++ {
				for _, incY := range []int{1, incs[k%len(incs)]} {
					alpha := float32(golden.Between(rng, -2, 2))
					if k%11 == 4 {
						alpha = 0
					}
					portCall(t, rec, im, rng, m, n, k, incs[(k/2)%len(incs)], incY, alpha, k%5 == 0)
					k++
				}
			}
		}
	})
}

// TestPortShapes takes larger matrices, strides and gaps between the rows, and special values of alpha.
func TestPortShapes(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(3)
		for i := 0; i < 1500; i++ {
			incs := []int{1, 1, 1 + rng.IntN(9)}
			alpha := float32(golden.Between(rng, -2, 2))
			if i%4 == 0 {
				alpha = []float32{0, 1, -1, 1e30, 1 / 1e30, float32(math.Inf(-1)), float32(math.NaN())}[rng.IntN(7)]
			}
			portCall(t, nil, im, rng, 1+rng.IntN(40), 1+rng.IntN(150), rng.IntN(60), incs[rng.IntN(3)], incs[rng.IntN(3)], alpha, i%3 == 0)
		}
	})
}

// portBlock returns a matrix whose part from [1][1] on is A, with the vectors x and y in
// row 0 and column 0 (or the other way around), as LAPACK routines have them.
func portBlock(rng *rand.Rand, k, m, n int) (all []float32, lda int, x, y []float32, incX, incY int) {
	lda = max(m, n) + 1 + k%3
	all = golden.Place[float32](k, (max(m, n)+1)*lda)
	golden.FillF32(rng, all, false)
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
			m, n := 1+rng.IntN(12), 1+i%40
			all, lda, x, y, incX, incY := portBlock(rng, i, m, n)
			a := all[lda+1:]
			before := append([]float32(nil), all...)
			want := append([]float32(nil), all...)
			refGer(m, n, 1.1, x, incX, y, incY, want[lda+1:], lda)
			c := rec.Case(im.Name, "matrix", m, n, before, lda, incX, incY)
			im.Fn(uintptr(m), uintptr(n), 1.1, x, uintptr(incX), y, uintptr(incY), a, uintptr(lda))
			if d := golden.Diff(all, want); d != "" {
				t.Fatalf("%s m=%d n=%d incX=%d incY=%d: %s", im.Name, m, n, incX, incY, d)
			}
			c.Out(all)
		}
	})
}

func portGo(m, n int, alpha float32, x []float32, incX int, y []float32, incY int, a []float32, lda int) {
	for i := 0; i < m; i++ {
		f, row := alpha*x[i*incX], a[i*lda:i*lda+n]
		if incY == 1 {
			y := y[:len(row)]
			for j, v := range y {
				row[j] += f * v
			}
			continue
		}
		for j := range row {
			row[j] += f * y[j*incY]
		}
	}
}

func BenchmarkPort(b *testing.B) {
	for _, s := range []struct{ m, n, inc int }{{3, 3, 1}, {8, 8, 1}, {5, 128, 1}, {40, 40, 1}, {40, 40, 2}, {200, 200, 1}} {
		a, x, y := make([]float32, s.m*s.n), make([]float32, s.m*s.inc), make([]float32, s.n*s.inc)
		rng := golden.NewRand(1)
		golden.FillF32(rng, x, false)
		golden.FillF32(rng, y, false)
		label := fmt.Sprintf("%dx%d_inc=%d", s.m, s.n, s.inc)
		golden.Bench(b, impls, label, 4*len(a), func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(uintptr(s.m), uintptr(s.n), 0.5, x, uintptr(s.inc), y, uintptr(s.inc), a, uintptr(s.n))
			}
		})
		golden.Ref(b, "go", label, 4*len(a), func(N int) {
			for i := 0; i < N; i++ {
				portGo(s.m, s.n, 0.5, x, s.inc, y, s.inc, a, s.n)
			}
		})
	}
}
