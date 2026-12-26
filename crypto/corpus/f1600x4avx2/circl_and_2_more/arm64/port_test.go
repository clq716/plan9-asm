//go:build arm64 || plan9_record

package keccakf1600

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(state *uint64, rc *[24]uint64, turbo bool)

// refPermute4 permutes the four states one after another.
func refPermute4(state *[100]uint64, permute func(a *[25]uint64)) {
	for j := 0; j < 4; j++ {
		var a [25]uint64
		for i := range a {
			a[i] = state[4*i+j]
		}
		permute(&a)
		for i := range a {
			state[4*i+j] = a[i]
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(group string, s *[100]uint64, i int, turbo bool) {
			t.Helper()
			rc := golden.New[[24]uint64](i)
			*rc = refRC
			if i%4 >= 2 { // the constants come from the caller
				golden.Fill(rng, rc[:])
			}
			first := 0
			if turbo {
				group += "turbo"
				first = 12
			}
			want := *s
			refPermute4(&want, func(a *[25]uint64) { refPermute(a, rc[first:]) })
			c := rec.Case(im.Name, group, s, rc, turbo)
			im.Fn(&s[0], rc, turbo)
			if d := golden.Diff(s[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(s)
		}
		// Both ends of a page are aligned to the 32 bytes that amd64 needs.
		state := func(i int) *[100]uint64 { return golden.New[[100]uint64](i) }
		for i := 0; i < 40; i++ {
			s := state(i)
			golden.Fill(rng, s[:])
			check(fmt.Sprint("random", i/8), s, i, false)
			check(fmt.Sprint("chained", i/8), s, i, true)
		}
		for i := 0; i < 24; i++ {
			s := state(i)
			golden.FillEdge(rng, s[:])
			check(fmt.Sprint("extremes", i/8), s, i, i%8 >= 4)
		}
		// One bit set in an otherwise empty state, and one bit clear in a full
		// one. The other states show whether anything leaks between them.
		for i := 0; i < 100; i++ {
			s := state(i)
			clear(s[:])
			s[i] = 1 << rng.IntN(64)
			if i%2 == 1 {
				for k := range s {
					s[k] = ^s[k]
				}
			}
			check(fmt.Sprint("onebit", i/10), s, i, i%3 == 0)
		}
	})
}

// TestPortZero compares two chained permutations of the zero state with the
// values of KeccakF-1600-IntermediateValues.txt of the Keccak team.
func TestPortZero(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		s := golden.New[[100]uint64](0)
		clear(s[:])
		for _, want := range [][5]uint64{
			{0xF1258F7940E1DDE7, 0x84D5CCF933C0478A, 0xD598261EA65AA9EE, 0xBD1547306F80494D, 0x8B284E056253D057},
			{0x2D5C954DF96ECB3C, 0x6A332CD07057B56D, 0x093D8D1270D76B6C, 0x8A20D9B25569D094, 0x4F9C4F99E5E7F156},
		} {
			im.Fn(&s[0], &refRC, false)
			for i, w := range want {
				if [4]uint64(s[4*i:]) != [4]uint64{w, w, w, w} {
					t.Fatalf("%s lane %d: got %016x want %016x", im.Name, i, s[4*i:4*i+4], w)
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	s := golden.New[[100]uint64](0)
	for _, turbo := range []bool{false, true} {
		label, first := "rounds=24", 0
		if turbo {
			label, first = "rounds=12", 12
		}
		golden.Bench(b, impls, label, 800, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&s[0], &refRC, turbo)
			}
		})
		golden.Ref(b, "go", label, 800, func(N int) {
			for i := 0; i < N; i++ {
				refPermute4(s, func(a *[25]uint64) { refUnrolled(a, first) })
			}
		})
	}
}
