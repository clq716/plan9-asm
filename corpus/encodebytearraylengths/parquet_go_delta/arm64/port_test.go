//go:build arm64 || plan9_record

package delta

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(lengths []int32, offsets []uint32)

// refEncode is the scalar definition.
func refEncode(lengths []int32, offsets []uint32) {
	offsets = offsets[:len(lengths)+1]
	for i := range lengths {
		lengths[i] = int32(offsets[i+1] - offsets[i])
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(100, 127, 128, 129, 1000) {
			for k := 0; k < 4; k++ {
				offsets := golden.Place[uint32](k, n+1)
				if k < 2 {
					golden.Fill(rng, offsets)
				} else {
					golden.FillEdge(rng, offsets)
				}
				want := make([]int32, n)
				refEncode(want, offsets)
				lengths := golden.Place[int32](k/2, n)
				c := rec.Case(im.Name, fmt.Sprint("n", n), offsets)
				im.Fn(lengths, offsets)
				if d := golden.Diff(lengths, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(lengths)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{4, 15, 32, 256, 4096} {
		lengths, offsets := make([]int32, n), make([]uint32, n+1)
		golden.Fill(golden.NewRand(1), offsets)
		label, bytes := fmt.Sprint("n=", n), 4*n
		golden.Bench(b, impls, label, bytes, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(lengths, offsets)
			}
		})
		golden.Ref(b, "go", label, bytes, func(N int) {
			for i := 0; i < N; i++ {
				refEncode(lengths, offsets)
			}
		})
	}
}
