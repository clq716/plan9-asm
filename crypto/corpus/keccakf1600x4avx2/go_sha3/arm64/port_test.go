//go:build arm64 || plan9_record

package sha3

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(a0, a1, a2, a3 *[200]byte)

// refBytes permutes a state stored as little-endian bytes.
func refBytes(s *[200]byte) {
	var a [25]uint64
	for i := range a {
		a[i] = binary.LittleEndian.Uint64(s[8*i:])
	}
	refPermute(&a, refRC[:])
	for i := range a {
		binary.LittleEndian.PutUint64(s[8*i:], a[i])
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// use says which state each of the four pointers names.
		check := func(group string, s *[4]*[200]byte, use [4]int) {
			t.Helper()
			var want [4][200]byte
			var in []any
			for i := range s {
				want[i] = *s[i]
				for _, u := range use {
					if u == i {
						refBytes(&want[i])
						in = append(in, s[i])
						break
					}
				}
			}
			c := rec.Case(im.Name, group, in...)
			im.Fn(s[use[0]], s[use[1]], s[use[2]], s[use[3]])
			for i := range s {
				if d := golden.Diff(s[i][:], want[i][:]); d != "" {
					t.Fatalf("%s %s pointers %v state %d: %s", im.Name, group, use, i, d)
				}
			}
			c.Out(in...)
		}
		all := [4]int{0, 1, 2, 3}
		states := func(i int) (s [4]*[200]byte) {
			for j := range s {
				if i%3 == 0 { // any alignment
					s[j] = (*[200]byte)(golden.Off[byte](rng.IntN(64), 200))
				} else {
					s[j] = golden.New[[200]byte](i + j)
				}
			}
			return
		}
		for i := 0; i < 32; i++ {
			s := states(i)
			for _, p := range s {
				golden.Fill(rng, p[:])
			}
			check(fmt.Sprint("random", i/8), &s, all)
			check(fmt.Sprint("chained", i/8), &s, all)
		}
		// Every way to pass the same state more than once.
		for i := 0; i < 256; i++ {
			use := [4]int{i & 3, i >> 2 & 3, i >> 4 & 3, i >> 6}
			seen := 0
			canonical := true // states are numbered by their first use
			for _, u := range use {
				canonical = canonical && u <= seen
				seen = max(seen, u+1)
			}
			if !canonical {
				continue
			}
			s := states(i)
			for _, p := range s {
				golden.Fill(rng, p[:])
			}
			check("samepointer", &s, use)
		}
		// One bit set in empty states, and one bit clear in full ones. The other
		// states show whether anything leaks between them.
		for i := 0; i < 100; i++ {
			s := states(i)
			for _, p := range s {
				clear(p[:])
			}
			s[i%4][2*i+rng.IntN(2)] = 1 << rng.IntN(8)
			if i/4%2 == 1 {
				for _, p := range s {
					for k := range p {
						p[k] = ^p[k]
					}
				}
			}
			check(fmt.Sprint("onebit", i/10), &s, all)
		}
	})
}

// TestPortZero compares two chained permutations of the zero state with the
// values of KeccakF-1600-IntermediateValues.txt of the Keccak team.
func TestPortZero(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		var s [4][200]byte
		for _, want := range [][3]uint64{
			{0xF1258F7940E1DDE7, 0x84D5CCF933C0478A, 0xD598261EA65AA9EE},
			{0x2D5C954DF96ECB3C, 0x6A332CD07057B56D, 0x093D8D1270D76B6C},
		} {
			im.Fn(&s[0], &s[1], &s[2], &s[3])
			for j := range s {
				for i, w := range want {
					if got := binary.LittleEndian.Uint64(s[j][8*i:]); got != w {
						t.Fatalf("%s state %d lane %d: got %016x want %016x", im.Name, j, i, got, w)
					}
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	var s [4][200]byte
	golden.Bench(b, impls, "states=4", 800, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&s[0], &s[1], &s[2], &s[3])
		}
	})
	var w [4][25]uint64
	golden.Ref(b, "go", "states=4", 800, func(N int) {
		for i := 0; i < N; i++ {
			for j := range w {
				refUnrolled(&w[j])
			}
		}
	})
}
