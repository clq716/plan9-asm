//go:build arm64 || plan9_record

package delta

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(offsets []uint32, prefix, suffix []int32)

// refOffsets is the scalar definition.
func refOffsets(offsets []uint32, prefix, suffix []int32) {
	total := uint32(0)
	prefix = prefix[:len(suffix)]
	offsets = offsets[:len(suffix)+1]
	for i := range suffix {
		offsets[i] = total
		total += uint32(prefix[i]) + uint32(suffix[i])
	}
	offsets[len(suffix)] = total
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(66, 127, 128, 129, 1000) {
			for k := 0; k < 4; k++ {
				prefix, suffix := golden.Place[int32](k, n), golden.Place[int32](k+1, n)
				switch k {
				case 0: // realistic lengths
					for i := range prefix {
						prefix[i], suffix[i] = rng.Int32N(16), rng.Int32N(100)
					}
				case 1:
					golden.FillEdge(rng, prefix)
					golden.FillEdge(rng, suffix)
				default:
					golden.Fill(rng, prefix)
					golden.Fill(rng, suffix)
				}
				want := make([]uint32, n+1)
				refOffsets(want, prefix, suffix)
				offsets := golden.Place[uint32](k, n+1)
				c := rec.Case(im.Name, fmt.Sprint("n", n), prefix, suffix)
				im.Fn(offsets, prefix, suffix)
				if d := golden.Diff(offsets, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(offsets)
			}
		}
		// The length comes from suffix; longer other slices are left alone.
		prefix, suffix, offsets := golden.Buf[int32](40), golden.Buf[int32](21), golden.Buf[uint32](50)
		golden.Fill(rng, prefix)
		golden.Fill(rng, suffix)
		want := append([]uint32(nil), offsets...)
		refOffsets(want, prefix, suffix)
		c := rec.Case(im.Name, "longer slices", prefix, suffix)
		im.Fn(offsets, prefix, suffix)
		if d := golden.Diff(offsets, want); d != "" {
			t.Fatalf("%s longer slices: %s", im.Name, d)
		}
		c.Out(offsets)
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{4, 15, 32, 256, 4096} {
		prefix, suffix, offsets := make([]int32, n), make([]int32, n), make([]uint32, n+1)
		for i := range prefix {
			prefix[i], suffix[i] = int32(i%5), int32(i%13)
		}
		label, bytes := fmt.Sprint("n=", n), 4*n
		golden.Bench(b, impls, label, bytes, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(offsets, prefix, suffix)
			}
		})
		golden.Ref(b, "go", label, bytes, func(N int) {
			for i := 0; i < N; i++ {
				refOffsets(offsets, prefix, suffix)
			}
		})
	}
}
