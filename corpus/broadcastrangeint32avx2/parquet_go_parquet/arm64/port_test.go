//go:build arm64 || plan9_record

package parquet

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst []int32, base int32)

// refRange is the definition and also the plain Go version of the benchmark.
func refRange(dst []int32, base int32) {
	for i := range dst {
		dst[i] = base + int32(i)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(130, 255, 256, 257, 1000, 4096) {
			for k := 0; k < 4; k++ {
				dst := golden.Place[int32](k, n)
				base := int32(rng.Uint32())
				switch k {
				case 2: // wraps around in the middle
					base = math.MaxInt32 - int32(n/2)
				case 3: // passes zero
					base = -int32(n / 3)
				}
				want := make([]int32, n)
				refRange(want, base)
				c := rec.Case(im.Name, fmt.Sprint("n", n), n, base)
				im.Fn(dst, base)
				if d := golden.Diff(dst, want); d != "" {
					t.Fatalf("%s n=%d base=%d: %s", im.Name, n, base, d)
				}
				c.Out(dst)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{5, 15, 50, 1024, 16384} {
		dst := make([]int32, n)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 4*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, int32(i))
			}
		})
		golden.Ref(b, "go", label, 4*n, func(N int) {
			for i := 0; i < N; i++ {
				refRange(dst, int32(i))
			}
		})
	}
}
