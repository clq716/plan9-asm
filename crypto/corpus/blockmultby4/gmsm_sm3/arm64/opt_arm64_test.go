package sm3

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	upstream "plan9asm/crypto/corpus/blockmultby4/gmsm_sm3/arm64/upstream"
	"plan9asm/crypto/internal/check"
)

type optFn = func(dig **[8]uint32, p **byte, buffer *byte, blocks int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialBlockMultBy4)},
	{Name: "opt", Need: "sm3", Enable: func() { useSM3 = true }, Fn: blockMultBy4},
	{Name: "opt-nosm3", Enable: func() { useSM3 = false }, Fn: blockMultBy4},
}

// The buffer is scratch space: gmsm's kdfBy4 does not read it afterwards, so it
// is not compared. The official code writes 68*16 bytes of it, the replacement
// stays within them.
const bufLen = 68 * 16

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, blocks := range []int{1, 2, 3, 5} {
			for k := 0; k < 4; k++ {
				var states [4]*[8]uint32
				var ptrs [4]*byte
				var msgs [4][]byte
				var want [4][8]uint32
				for s := range states {
					states[s] = check.New[[8]uint32](k + s)
					check.Fill(rng, states[s][:])
					if k == 3 {
						check.FillEdge(rng, states[s][:])
					}
					msgs[s] = check.Place[byte](k+s, 64*blocks)
					check.Fill(rng, msgs[s])
					if k == 2 {
						check.FillEdge(rng, msgs[s])
					}
					ptrs[s] = &msgs[s][0]
					want[s] = *states[s]
					for b := 0; b < blocks; b++ {
						refCompress(&want[s], msgs[s][64*b:])
					}
				}
				buf := check.Place[byte](k, bufLen+8*(k&1))[8*(k&1):] // also not 16-byte aligned
				ins := []any{msgs[0], msgs[1], msgs[2], msgs[3], states[0][:], states[1][:], states[2][:], states[3][:]}
				c := rec.Case(im.Name, fmt.Sprint("blocks", blocks), ins...)
				im.Fn(&states[0], &ptrs[0], &buf[0], blocks)
				for s := range states {
					if *states[s] != want[s] {
						t.Fatalf("%s: blocks=%d k=%d stream %d: %x, want %x", im.Name, blocks, k, s, *states[s], want[s])
					}
				}
				c.Out(states[0][:], states[1][:], states[2][:], states[3][:])
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(2)
	var states [4][8]uint32
	var digs [4]*[8]uint32
	var ptrs [4]*byte
	msg := make([]byte, 4*128)
	check.Fill(rng, msg)
	for s := range digs {
		digs[s] = &states[s]
		ptrs[s] = &msg[128*s]
	}
	buf := make([]byte, bufLen)
	for _, blocks := range []int{1, 2} {
		check.Bench(b, impls[:2], fmt.Sprint("blocks=", blocks), 4*64*blocks, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&digs[0], &ptrs[0], &buf[0], blocks)
			}
		})
	}
}

// refCompress is the SM3 compression function (GB/T 32905-2016).
func refCompress(v *[8]uint32, p []byte) {
	var w [68]uint32
	for i := 0; i < 16; i++ {
		w[i] = binary.BigEndian.Uint32(p[4*i:])
	}
	p1 := func(x uint32) uint32 { return x ^ bits.RotateLeft32(x, 15) ^ bits.RotateLeft32(x, 23) }
	for i := 16; i < 68; i++ {
		w[i] = p1(w[i-16]^w[i-9]^bits.RotateLeft32(w[i-3], 15)) ^ bits.RotateLeft32(w[i-13], 7) ^ w[i-6]
	}
	a, b, c, d, e, f, g, h := v[0], v[1], v[2], v[3], v[4], v[5], v[6], v[7]
	for j := 0; j < 64; j++ {
		tj := uint32(0x79cc4519)
		if j >= 16 {
			tj = 0x7a879d8a
		}
		ss1 := bits.RotateLeft32(bits.RotateLeft32(a, 12)+e+bits.RotateLeft32(tj, j%32), 7)
		ss2 := ss1 ^ bits.RotateLeft32(a, 12)
		var ff, gg uint32
		if j < 16 {
			ff, gg = a^b^c, e^f^g
		} else {
			ff, gg = a&b|a&c|b&c, e&f|^e&g
		}
		tt1 := ff + d + ss2 + (w[j] ^ w[j+4])
		tt2 := gg + h + ss1 + w[j]
		d, c, b, a = c, bits.RotateLeft32(b, 9), a, tt1
		h, g, f, e = g, bits.RotateLeft32(f, 19), e, tt2^bits.RotateLeft32(tt2, 9)^bits.RotateLeft32(tt2, 17)
	}
	v[0] ^= a
	v[1] ^= b
	v[2] ^= c
	v[3] ^= d
	v[4] ^= e
	v[5] ^= f
	v[6] ^= g
	v[7] ^= h
}
