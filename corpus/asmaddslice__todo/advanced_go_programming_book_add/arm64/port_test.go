//go:build arm64 || plan9_record

package add

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst, a, b []int)

// The contract is that nothing changes, so the reference is a copy made before the call.
func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(20, 100) {
			for k := 0; k < 4; k++ {
				var s, want [3][]int
				for i := range s {
					s[i] = golden.Place[int](k+i, max(0, n+(k%3)*(i-1)))
					golden.Fill(rng, s[i])
					want[i] = append([]int(nil), s[i]...)
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), s[0], s[1], s[2])
				im.Fn(s[0], s[1], s[2])
				for i := range s {
					if d := golden.Diff(s[i], want[i]); d != "" {
						t.Fatalf("%s n=%d k=%d: slice %d was modified: %s", im.Name, n, k, i, d)
					}
				}
				c.Out(s[0], s[1], s[2])
			}
		}
	})
}

func refAddSlice(dst, a, b []int) {}

func BenchmarkPort(b *testing.B) {
	x := make([]int, 8)
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(x, x, x)
		}
	})
	golden.Ref(b, "go", "call", 0, func(N int) {
		for i := 0; i < N; i++ {
			refAddSlice(x, x, x)
		}
	})
}
