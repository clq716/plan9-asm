//go:build arm64 || plan9_record

package calc

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dense *float32, denseLength int, indices *int32, values *float32, count int) float32

// refSparseDot adds the products of even and of odd entries separately, each
// product rounded to float32 before the addition.
func refSparseDot(dense []float32, indices []int32, values []float32) float32 {
	var sum [2]float32
	for k, i := range indices {
		p := float32(dense[i] * values[k])
		sum[k%2] += p
	}
	return sum[0] + sum[1]
}

// portInput returns n entries over a dense vector of m elements. Both ends of
// dense are reached.
func portInput(rng *rand.Rand, k, m, n int, special bool) (dense []float32, indices []int32, values []float32) {
	dense, indices, values = golden.Place[float32](k, m), golden.Place[int32](k/2, n), golden.Place[float32](k+1, n)
	golden.FillF32(rng, dense, special)
	golden.FillF32(rng, values, special)
	for i := range indices {
		indices[i] = int32(rng.IntN(m))
		switch rng.IntN(8) {
		case 0:
			indices[i] = 0
		case 1:
			indices[i] = int32(m - 1)
		}
	}
	return
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(40, 63, 64, 65, 200) {
			for k := 0; k < 10; k++ {
				dense, indices, values := portInput(rng, k, 1+rng.IntN(300), n, k >= 8)
				if k == 7 { // all products are -0, the result is +0
					for i := range values {
						values[i] = float32(math.Copysign(0, -1))
					}
					for i := range dense {
						dense[i] = 1
					}
				}
				want := refSparseDot(dense, indices, values)
				var pi *int32
				var pv *float32
				if n > 0 {
					pi, pv = &indices[0], &values[0]
				}
				pd := &dense[0]
				c := rec.Case(im.Name, fmt.Sprint("n", n), dense, indices, values)
				got := im.Fn(pd, len(dense), pi, pv, n)
				if !golden.Same(got, want) {
					t.Fatalf("%s n=%d k=%d: got %v want %v", im.Name, n, k, got, want)
				}
				c.Out(got)
			}
		}
	})
}

var portSink float32

func BenchmarkPort(b *testing.B) {
	const m = 1024
	rng := golden.NewRand(1)
	for _, n := range []int{2, 5, 8, -8, 32, 128, 1000} {
		// -8: 1 to 8 entries, different in each of 4096 calls
		label, size := fmt.Sprint("n=", n), n
		if n < 0 {
			label, size = "n=1..8", 4
		}
		counts := make([]int, 4096)
		for i := range counts {
			if counts[i] = n; n < 0 {
				counts[i] = 1 + rng.IntN(-n)
			}
		}
		dense, indices, values := portInput(rng, 0, m, 9000, false)
		golden.Bench(b, impls, label, 4*size, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				at := i * 8 % 8000
				portSink += fn(&dense[0], m, &indices[at], &values[at], counts[i%len(counts)])
			}
		})
		golden.Ref(b, "go", label, 4*size, func(N int) {
			for i := 0; i < N; i++ {
				at := i * 8 % 8000
				n := counts[i%len(counts)]
				portSink += portPlain(dense, indices[at:at+n], values[at:at+n])
			}
		})
	}
}

//go:noinline
func portPlain(dense []float32, indices []int32, values []float32) float32 {
	var sum, other float32 // of this entry and of the one after it, in turn
	values = values[:len(indices)]
	for k, i := range indices {
		sum, other = other, sum+float32(dense[i]*values[k])
	}
	return sum + other
}
