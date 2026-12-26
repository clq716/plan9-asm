//go:build arm64 || plan9_record

package keccakx4

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(state *State4, out0, out1, out2, out3 *byte, lanes int)

func refCopyOut(state *State4, outs *[4][]byte, lanes int) {
	for j := range outs {
		out := outs[j]
		for i := 0; i < lanes; i++ {
			binary.LittleEndian.PutUint64(out[8*i:8*i+8], state[4*i+j])
		}
	}
}

// refFast is the same with one loop over the lanes, the fastest plain Go version.
func refFast(state *State4, out0, out1, out2, out3 []byte) {
	s := state[:]
	for len(s) >= 4 && len(out0) >= 8 && len(out1) >= 8 && len(out2) >= 8 && len(out3) >= 8 {
		binary.LittleEndian.PutUint64(out0, s[0])
		binary.LittleEndian.PutUint64(out1, s[1])
		binary.LittleEndian.PutUint64(out2, s[2])
		binary.LittleEndian.PutUint64(out3, s[3])
		s, out0, out1, out2, out3 = s[4:], out0[8:], out1[8:], out2[8:], out3[8:]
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
				var got, want [4][]byte
				var p [4]*byte
				for j := range got {
					// The outputs end or start at an inaccessible page, in all
					// combinations, or have any alignment. They keep at least one
					// byte, which must not change, if no lane is written.
					n := 8 * max(lanes, 0)
					switch {
					case n == 0:
						got[j] = golden.Place[byte](k+j, 1)
					case k < 4:
						got[j] = golden.Place[byte](k>>(j&1)+j>>1, n)
					default:
						got[j] = golden.Off[byte](rng.IntN(64), n)
					}
					want[j] = append([]byte(nil), got[j]...)
					p[j] = &got[j][0]
				}
				refCopyOut(state, &want, lanes)
				c := rec.Case(im.Name, fmt.Sprint("lanes", lanes), state, lanes)
				im.Fn(state, p[0], p[1], p[2], p[3], lanes)
				for j := range got {
					if d := golden.Diff(got[j], want[j]); d != "" {
						t.Fatalf("%s lanes=%d k=%d output %d: %s", im.Name, lanes, k, j, d)
					}
				}
				if lanes > 0 {
					c.Out(got[0], got[1], got[2], got[3])
				} else {
					c.Out()
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	state := golden.New[State4](0)
	for _, lanes := range []int{1, 4, 17, 21} { // 17 and 21 are the rates of SHAKE256 and SHAKE128
		n := 8 * lanes
		o0, o1, o2, o3 := make([]byte, n), make([]byte, n), make([]byte, n), make([]byte, n)
		label := fmt.Sprint("lanes=", lanes)
		golden.Bench(b, impls, label, 4*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(state, &o0[0], &o1[0], &o2[0], &o3[0], lanes)
			}
		})
		golden.Ref(b, "go", label, 4*n, func(N int) {
			for i := 0; i < N; i++ {
				refFast(state, o0, o1, o2, o3)
			}
		})
	}
}
