//go:build arm64 || plan9_record

// Origin: goLengths from parquet-go/parquet-go, encoding/delta/length_byte_array_purego.go (Apache-2.0).

package delta

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(offsets []uint32, lengths []int32) (lastOffset uint32, invalidLength int32, large bool)

// refLengths defines the result. The value of invalidLength depends on the
// position: -1 for a negative length in a full group of four, otherwise the
// length itself, where the last one wins.
func refLengths(offsets []uint32, lengths []int32) (last uint32, invalid int32, large bool) {
	offsets = offsets[:len(lengths)+1]
	for i, n := range lengths {
		offsets[i] = last
		last += uint32(n)
		large = large || last > 1<<31-1
		if n < 0 {
			invalid = -1
			if i >= len(lengths)&^3 {
				invalid = n
			}
		}
	}
	offsets[len(lengths)] = last
	return
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		run := func(group string, k, n int, fill func(s []int32)) {
			t.Helper()
			lengths := golden.Place[int32](k, n)
			fill(lengths)
			want := make([]uint32, n+1)
			wantLast, wantInvalid, wantLarge := refLengths(want, lengths)
			offsets := golden.Place[uint32](k/2, n+1)
			c := rec.Case(im.Name, group, lengths)
			last, invalid, large := im.Fn(offsets, lengths)
			if last != wantLast || invalid != wantInvalid || large != wantLarge {
				t.Fatalf("%s %s k=%d: got %d %d %v, want %d %d %v", im.Name, group, k, last, invalid, large, wantLast, wantInvalid, wantLarge)
			}
			if d := golden.Diff(offsets, want); d != "" {
				t.Fatalf("%s %s k=%d: %s", im.Name, group, k, d)
			}
			c.Out(offsets, last, invalid, large)
		}
		small := func(s []int32) {
			for i := range s {
				s[i] = rng.Int32N(100)
			}
		}
		for _, n := range golden.Lens(66, 127, 128, 129, 1000) {
			group := fmt.Sprint("n", n)
			for k := 0; k < 4; k++ {
				run(group, k, n, small)
			}
			run(group, 0, n, func(s []int32) { golden.Fill(rng, s) })
			run(group, 1, n, func(s []int32) { golden.FillEdge(rng, s) })
			// Moderate lengths: the sum passes 2^31 slowly, and wraps for long inputs.
			run(group, 2, n, func(s []int32) {
				for i := range s {
					s[i] = 1<<27 + rng.Int32N(1<<27)
				}
			})
		}
		for _, n := range []int{3, 7, 23, 39} {
			for at := 0; at < n; at++ {
				group := fmt.Sprint("n", n, " flags")
				// One negative length; the total stays below 2^31 whenever it can.
				run(group, at, n, func(s []int32) { small(s); s[at] = -1 - int32(at) })
				// Exactly one sum has bit 31 set: +1<<31-1 +1, then back by a wrap.
				run(group, at, n, func(s []int32) {
					clear(s)
					s[0] += 1<<31 - 1
					s[at]++
					if at == 0 {
						s[0] = 1<<31 - 1
					}
					if at+1 < n {
						s[at+1] = -1 << 31
					}
				})
				// The sum crosses 2^31 at this position and stays there.
				run(group, at, n, func(s []int32) { clear(s); s[at] = 1<<31 - 1; s[n-1] += 5 * int32(at&1) })
				run(group, at, n, func(s []int32) {
					clear(s)
					s[0] = 1 << 30
					if at > 0 {
						s[at] = 1 << 30
					}
				})
			}
		}
	})
}

var sink uint32

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{4, 15, 32, 256, 4096} {
		lengths, offsets := make([]int32, n), make([]uint32, n+1)
		for i := range lengths {
			lengths[i] = int32(i % 53)
		}
		label, bytes := fmt.Sprint("n=", n), 4*n
		golden.Bench(b, impls, label, bytes, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				last, _, _ := fn(offsets, lengths)
				sink += last
			}
		})
		golden.Ref(b, "go", label, bytes, func(N int) {
			for i := 0; i < N; i++ {
				last, _, _ := goLengths(offsets, lengths)
				sink += last
			}
		})
	}
}

// goLengths is the loop the upstream project uses without assembly.
func goLengths(offsets []uint32, lengths []int32) (uint32, int32, bool) {
	last, seen := uint32(0), uint32(0)
	for i, n := range lengths {
		if n < 0 {
			return last, n, false
		}
		offsets[i] = last
		last += uint32(n)
		seen |= last
	}
	offsets[len(lengths)] = last
	return last, 0, seen > 1<<31-1
}
