//go:build arm64 || plan9_record

package keccakx4

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(state *State4)

// refPermute4 permutes the four states one after another.
func refPermute4(state *State4, permute func(a *[25]uint64)) {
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
		check := func(group string, s *State4) {
			t.Helper()
			want := *s
			refPermute4(&want, func(a *[25]uint64) { refPermute(a, refRC[:]) })
			c := rec.Case(im.Name, group, s)
			im.Fn(s)
			if d := golden.Diff(s[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(s)
		}
		// Off moves the state through all alignments of its type.
		state := func(i int) *State4 {
			if i%3 == 0 {
				return (*State4)(golden.Off[uint64](8*(i%8), 100))
			}
			return golden.New[State4](i)
		}
		for i := 0; i < 40; i++ {
			s := state(i)
			golden.Fill(rng, s[:])
			check(fmt.Sprint("random", i/8), s)
			check(fmt.Sprint("chained", i/8), s)
		}
		for i := 0; i < 24; i++ {
			s := state(i)
			golden.FillEdge(rng, s[:])
			check(fmt.Sprint("extremes", i/8), s)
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
			check(fmt.Sprint("onebit", i/10), s)
		}
	})
}

// TestPortZero compares two chained permutations of the zero state with the
// values of KeccakF-1600-IntermediateValues.txt of the Keccak team.
func TestPortZero(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		var s State4
		for _, want := range [][5]uint64{
			{0xF1258F7940E1DDE7, 0x84D5CCF933C0478A, 0xD598261EA65AA9EE, 0xBD1547306F80494D, 0x8B284E056253D057},
			{0x2D5C954DF96ECB3C, 0x6A332CD07057B56D, 0x093D8D1270D76B6C, 0x8A20D9B25569D094, 0x4F9C4F99E5E7F156},
		} {
			im.Fn(&s)
			for i, w := range want {
				if [4]uint64(s[4*i:]) != [4]uint64{w, w, w, w} {
					t.Fatalf("%s lane %d: got %016x want %016x", im.Name, i, s[4*i:4*i+4], w)
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	var s State4
	golden.Bench(b, impls, "states=4", 800, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&s)
		}
	})
	golden.Ref(b, "go", "states=4", 800, func(N int) {
		for i := 0; i < N; i++ {
			refPermute4(&s, refUnrolled)
		}
	})
}
