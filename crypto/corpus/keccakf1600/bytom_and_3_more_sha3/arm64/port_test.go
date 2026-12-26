//go:build arm64 || plan9_record

package sha3

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(a *[25]uint64)

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(group string, a *[25]uint64) {
			t.Helper()
			want := *a
			refPermute(&want, refRC[:])
			c := rec.Case(im.Name, group, a)
			im.Fn(a)
			if d := golden.Diff(a[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(a)
		}
		for i := 0; i < 64; i++ {
			a := golden.New[[25]uint64](i)
			golden.Fill(rng, a[:])
			check(fmt.Sprint("random", i/8), a)
			check(fmt.Sprint("chained", i/8), a)
		}
		for i := 0; i < 32; i++ {
			a := golden.New[[25]uint64](i)
			golden.FillEdge(rng, a[:])
			check(fmt.Sprint("extremes", i/8), a)
		}
		// One bit set in an otherwise empty state, and one bit clear in a full one.
		for i := 0; i < 50; i++ {
			a := golden.New[[25]uint64](i)
			clear(a[:])
			a[i%25] = 1 << rng.IntN(64)
			if i >= 25 {
				for j := range a {
					a[j] = ^a[j]
				}
			}
			check(fmt.Sprint("onebit", i/25), a)
		}
	})
}

// TestPortZero compares two chained permutations of the zero state with the
// values of KeccakF-1600-IntermediateValues.txt of the Keccak team.
func TestPortZero(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		var a [25]uint64
		for _, want := range [][5]uint64{
			{0xF1258F7940E1DDE7, 0x84D5CCF933C0478A, 0xD598261EA65AA9EE, 0xBD1547306F80494D, 0x8B284E056253D057},
			{0x2D5C954DF96ECB3C, 0x6A332CD07057B56D, 0x093D8D1270D76B6C, 0x8A20D9B25569D094, 0x4F9C4F99E5E7F156},
		} {
			im.Fn(&a)
			if [5]uint64(a[:5]) != want {
				t.Fatalf("%s: got %016x want %016x", im.Name, a[:5], want)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	var a [25]uint64
	golden.Bench(b, impls, "state", 200, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&a)
		}
	})
	golden.Ref(b, "go", "state", 200, func(N int) {
		for i := 0; i < N; i++ {
			refUnrolled(&a)
		}
	})
	portRefs(b, &a)
}
