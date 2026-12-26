package sm4

import (
	"encoding/binary"
	"fmt"
	"testing"

	upstream "plan9asm/crypto/corpus/gcmsm4finish/gmsm_sm4/arm64/upstream"
	"plan9asm/crypto/internal/check"
)

type optFn = func(productTable *[256]byte, tagMask, T *[16]byte, pLen, dLen uint64)

var impls = []check.Impl[optFn]{
	{Name: "official", Need: "pmull", Fn: check.Cast[optFn](upstream.OfficialGcmSm4Finish)},
	{Name: "opt", Need: "pmull", Fn: gcmSm4Finish},
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		lens := []uint64{0, 1, 12, 13, 16, 255, 1 << 32, 1<<61 - 1, 1 << 61, 1<<64 - 1}
		for i := 0; i < 64; i++ {
			var h v128
			check.Fill(rng, h[:])
			tbl := gcmTable(h, true)
			mask, tag := check.New[[16]byte](i), check.New[[16]byte](i+1)
			check.FillEdge(rng, mask[:])
			check.FillEdge(rng, tag[:])
			var pl, dl [2]uint64
			check.Fill(rng, pl[:])
			check.Fill(rng, dl[:])
			pLen, dLen := pl[0], dl[0]
			if i < 50 {
				pLen, dLen = lens[i%10], lens[i/5%10]
			} else if i < 58 {
				pLen, dLen = pl[0]>>(pl[1]&63), dl[0]>>(dl[1]&63)
			}
			c := rec.Case(im.Name, fmt.Sprint("table", i%2), tbl[:], mask[:], tag[:], pLen, dLen)
			im.Fn(tbl, mask, tag, pLen, dLen)
			c.Out(tag[:], mask[:])
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(2)
	var h v128
	check.Fill(rng, h[:])
	tbl := gcmTable(h, true)
	var mask [16]byte
	var tags [8][16]byte
	check.Fill(rng, mask[:])
	// chain: every call reads the tag the call before wrote, as for one message
	check.Bench(b, impls, "chain", 16, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(tbl, &mask, &tags[0], 1024, 13)
		}
	})
	check.Bench(b, impls, "indep", 16, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(tbl, &mask, &tags[i&7], 1024, 13)
		}
	})
}

type v128 [2]uint64 // D[0], D[1] of a vector register

func clmul(a, b uint64) v128 { // PMULL
	var r v128
	for i := uint(0); i < 64; i++ {
		if b>>i&1 == 1 {
			r[0] ^= a << i
			if i > 0 {
				r[1] ^= a >> (64 - i)
			}
		}
	}
	return r
}

func xor(a, b v128) v128 { return v128{a[0] ^ b[0], a[1] ^ b[1]} }

// ext8 is VEXT $8, m, n, d.
func ext8(m, n v128) v128 { return v128{n[1], m[0]} }

// gcmTable models gmsm's gcmSm4Init (gcm_arm64.s, MIT): the products are the
// same instructions, so the powers of H are consistent as in gmsm. With double,
// h is the encrypted zero block, otherwise h is already H·2 (the last entry).
func gcmTable(h v128, double bool) *[256]byte {
	poly, zero := v128{0xC2 << 56, 1}, v128{}
	b0 := h
	if double {
		mask := uint64(int64(h[0]) >> 63)
		t1 := v128{mask & poly[0], mask & poly[1]}
		t2 := ext8(zero, v128{h[0] >> 63, h[1] >> 63})
		t2 = v128{h[0]<<1 | t2[0]&1, h[1]<<1 | t2[1]&1}
		b0 = xor(t1, t2)
	}
	b1 := xor(ext8(b0, b0), b0)
	tbl := new([256]byte)
	put := func(off int, x v128) {
		binary.LittleEndian.PutUint64(tbl[off:], x[0])
		binary.LittleEndian.PutUint64(tbl[off+8:], x[1])
	}
	put(224, b0)
	put(240, b1)
	b2, b3 := b0, b1
	for off := 192; off >= 0; off -= 32 {
		t1 := clmul(b0[0], b2[0])
		t0 := clmul(b0[1], b2[1])
		t2 := clmul(b1[0], b3[0])
		t2 = xor(xor(t2, t0), t1)
		t3 := ext8(zero, t2)
		t2 = ext8(t2, zero)
		t0, t1 = xor(t2, t0), xor(t3, t1)
		t2 = clmul(poly[0], t0[0])
		t0 = xor(t2, ext8(t0, t0))
		t2 = clmul(poly[0], t0[0])
		t0 = xor(t2, ext8(t0, t0))
		b2 = xor(t1, t0)
		b3 = b2
		b2 = ext8(b2, b2)
		b3 = xor(b2, b3)
		put(off, b2)
		put(off+16, b3)
	}
	return tbl
}
