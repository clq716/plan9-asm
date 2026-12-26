//go:build arm64 || plan9_record

package delta

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst []int32, minDelta, lastValue int32) int32

// refDecode is the scalar definition.
func refDecode(dst []int32, minDelta, lastValue int32) int32 {
	for i, d := range dst {
		lastValue += d + minDelta
		dst[i] = lastValue
	}
	return lastValue
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(66, 127, 128, 129, 1000) {
			for k := 0; k < 4; k++ {
				dst := golden.Place[int32](k, n)
				minDelta, last := int32(rng.Uint64()), int32(rng.Uint64())
				switch k {
				case 2:
					golden.FillEdge(rng, dst)
				case 3: // one element only, so every sum before and after it is known
					clear(dst)
					if n > 0 {
						dst[rng.IntN(n)] = 1 << 30
					}
					minDelta, last = int32(n%3-1), -5
				default:
					golden.Fill(rng, dst)
				}
				want := append([]int32(nil), dst...)
				wantLast := refDecode(want, minDelta, last)
				c := rec.Case(im.Name, fmt.Sprint("n", n), dst, minDelta, last)
				got := im.Fn(dst, minDelta, last)
				if got != wantLast {
					t.Fatalf("%s n=%d k=%d: returned %d, want %d", im.Name, n, k, got, wantLast)
				}
				if d := golden.Diff(dst, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(dst, got)
			}
		}
	})
}

var sink int32

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{4, 15, 32, 128, 4096} {
		dst := make([]int32, n)
		label, bytes := fmt.Sprint("n=", n), 4*n
		golden.Bench(b, impls, label, bytes, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				sink += fn(dst, 3, int32(i))
			}
		})
		golden.Ref(b, "go", label, bytes, func(N int) {
			for i := 0; i < N; i++ {
				sink += refDecode(dst, 3, int32(i))
			}
		})
	}
}
