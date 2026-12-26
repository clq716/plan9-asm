//go:build arm64 || plan9_record

package compress

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(state *State, msg []byte, counter uint64)

func portCase(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, state *State, msg []byte, counter uint64) {
	t.Helper()
	want, fast := *state, *state
	refBlocks(&want, msg, counter)
	refGeneric(&fast, msg, counter)
	if fast != want {
		t.Fatalf("%s: the two references disagree", group)
	}
	c := rec.Case(im.Name, group, state, msg, counter)
	im.Fn(state, msg, counter)
	if *state != want {
		t.Fatalf("%s %s: got %08x want %08x", im.Name, group, *state, want)
	}
	c.Out(state)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		state := func(k int) *State {
			s := golden.New[State](k)
			golden.Fill(rng, s.CV[:])
			golden.Fill(rng, s.S[:])
			return s
		}
		// Whole blocks, and partial blocks at the end, which are ignored.
		for _, nb := range []int{1, 2, 3, 4, 5, 8, 17} {
			for k, tail := range []int{0, 0, 0, 0, 1, 31, 32, 63} {
				s, msg := state(k), golden.Place[byte](k, 64*nb+tail)
				golden.Fill(rng, msg)
				if k%4 == 1 {
					clear(s.S[:])
				}
				portCase(t, rec, im, fmt.Sprint("blocks", nb), s, msg, rng.Uint64())
			}
		}
		// The bit counter carries from the low into the high word in the first
		// or in a later block, and wraps around at 2^64.
		for _, lo := range []uint32{0, 1, 511, 512, 1<<32 - 1025, 1<<32 - 1024, 1<<32 - 513, 1<<32 - 512, 1<<32 - 1} {
			for i, hi := range []uint32{0, 1, 0x7fffffff, 0xffffffff} {
				s, msg := state(i), golden.Place[byte](i, 64*4)
				golden.Fill(rng, msg)
				portCase(t, rec, im, fmt.Sprintf("counter%08x", lo), s, msg, uint64(hi)<<32|uint64(lo))
			}
		}
		for k := 0; k < 16; k++ {
			s, msg := state(k), golden.Place[byte](k, 64*2)
			golden.FillEdge(rng, s.CV[:])
			golden.FillEdge(rng, s.S[:])
			golden.FillEdge(rng, msg)
			portCase(t, rec, im, "extremes", s, msg, 512)
		}
		// A single one-bit in every message position pins down the schedule.
		for i := 0; i < 512; i += 7 {
			s, msg := state(i), golden.Place[byte](i, 64)
			clear(msg)
			msg[i/8] = 1 << (i % 8)
			portCase(t, rec, im, "onebit", s, msg, 512)
		}
		for i := 0; i < 16; i++ {
			s, msg := state(i), golden.Off[byte](i, 64*2)
			golden.Fill(rng, msg)
			portCase(t, rec, im, "offset", s, msg, 1024)
		}
	})
}

// TestPortDigest hashes whole messages, padding included.
func TestPortDigest(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, v := range []struct {
			msg  []byte
			want string
		}{
			// section 2.1.5 of the submission
			{make([]byte, 1), "0ce8d4ef4dd7cd8d62dfded9d4edb0a774ae6a41929a74da23109e8f11139c87"},
			{make([]byte, 72), "d419bad32d504fb7d44d460c42c5593fe544fa4c135dec31e21bd9abdcc22d41"},
		} {
			s := State{CV: [8]uint32{0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19}}
			n := uint64(len(v.msg))
			if n > 64 {
				im.Fn(&s, v.msg, 512)
			}
			var last [64]byte
			copy(last[:], v.msg[n&^63:])
			last[n%64] = 0x80
			last[55] |= 1
			binary.BigEndian.PutUint64(last[56:], 8*n)
			im.Fn(&s, last[:], 8*n)
			var sum []byte
			for _, x := range s.CV {
				sum = binary.BigEndian.AppendUint32(sum, x)
			}
			if got := hex.EncodeToString(sum); got != v.want {
				t.Fatalf("%s: BLAKE-256 of %d bytes = %s, want %s", im.Name, n, got, v.want)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, nb := range []int{1, 2, 16, 256} {
		n := 64 * nb
		msg, label := make([]byte, n), fmt.Sprint("n=", n)
		golden.Fill(golden.NewRand(1), msg)
		var s State
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&s, msg, 512)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refGeneric(&s, msg, 512)
			}
		})
	}
}
