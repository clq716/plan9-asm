//go:build arm64 || plan9_record

package keccakx4

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(state *State4, in0, in1, in2, in3 *byte, lanes int)

func refXorIn(state *State4, ins *[4][]byte, lanes int) {
	for j := range ins {
		in := ins[j]
		for i := 0; i < lanes; i++ {
			state[4*i+j] ^= binary.LittleEndian.Uint64(in[8*i : 8*i+8])
		}
	}
}

// refFast is the same with one loop over the lanes, the fastest plain Go version.
func refFast(state *State4, in0, in1, in2, in3 []byte) {
	s := state[:]
	for len(s) >= 4 && len(in0) >= 8 && len(in1) >= 8 && len(in2) >= 8 && len(in3) >= 8 {
		s[0] ^= binary.LittleEndian.Uint64(in0)
		s[1] ^= binary.LittleEndian.Uint64(in1)
		s[2] ^= binary.LittleEndian.Uint64(in2)
		s[3] ^= binary.LittleEndian.Uint64(in3)
		s, in0, in1, in2, in3 = s[4:], in0[8:], in1[8:], in2[8:], in3[8:]
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for lanes := -4; lanes <= 25; lanes++ {
			for k := 0; k < 8; k++ {
				state := golden.New[State4](k)
				golden.Fill(rng, state[:])
				var in [4][]byte
				var p [4]*byte
				for j := range in {
					// The inputs end or start at an inaccessible page, in all
					// combinations, or have any alignment.
					n := max(8*lanes, 1)
					if k < 4 {
						in[j] = golden.Place[byte](k>>(j&1)+j>>1, n)
					} else {
						in[j] = golden.Off[byte](rng.IntN(64), n)
					}
					if j > 0 && k%4 == 3 { // the same input more than once
						in[j] = in[rng.IntN(j)]
					} else {
						golden.Fill(rng, in[j])
					}
					p[j] = &in[j][0]
				}
				want := *state
				refXorIn(&want, &in, lanes)
				c := rec.Case(im.Name, fmt.Sprint("lanes", lanes), state, in[0], in[1], in[2], in[3], lanes)
				im.Fn(state, p[0], p[1], p[2], p[3], lanes)
				if d := golden.Diff(state[:], want[:]); d != "" {
					t.Fatalf("%s lanes=%d k=%d: %s", im.Name, lanes, k, d)
				}
				c.Out(state)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	state := golden.New[State4](0)
	for _, lanes := range []int{1, 4, 17, 21} { // 17 and 21 are the rates of SHAKE256 and SHAKE128
		n := 8 * lanes
		i0, i1, i2, i3 := make([]byte, n), make([]byte, n), make([]byte, n), make([]byte, n)
		label := fmt.Sprint("lanes=", lanes)
		golden.Bench(b, impls, label, 4*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(state, &i0[0], &i1[0], &i2[0], &i3[0], lanes)
			}
		})
		golden.Ref(b, "go", label, 4*n, func(N int) {
			for i := 0; i < N; i++ {
				refFast(state, i0, i1, i2, i3)
			}
		})
	}
}
