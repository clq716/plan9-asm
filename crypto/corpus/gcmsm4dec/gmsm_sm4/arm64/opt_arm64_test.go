package sm4

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"testing"

	upstream "plan9asm/crypto/corpus/gcmsm4dec/gmsm_sm4/arm64/upstream"
	"plan9asm/crypto/internal/check"
)

type optFn = func(productTable *[256]byte, dst, src []byte, ctr, T *[16]byte, rk []uint32)

var impls = []check.Impl[optFn]{
	{Name: "official", Need: "aes pmull", Fn: check.Cast[optFn](upstream.OfficialGcmSm4Dec)},
	{Name: "opt", Need: "aes pmull sm4", Enable: func() { useSM4E = true }, Fn: gcmSm4Dec},
	{Name: "opt-nosm4", Need: "aes pmull", Enable: func() { useSM4E = false }, Fn: gcmSm4Dec},
}

// The table of gmsm's gcmSm4Init for key 0123456789abcdeffedcba9876543210
// (corpus/gcmsm4data/gmsm_sm4/upstream/function_test.go), to check gcmTable.
const fixture = "6cc6398a88e02616efe02875211f104b832611ffa9ff365d832611ffa9ff365db850c2b3d6faa702d1990739ba1568a769c9c58a6cefcfa569c9c58a6cefcfa5b1a41462debd1b00c465caca557f2b7275c1dea88bc2307275c1dea88bc230720030ab912a73b71c85f658150945b97285c6f38423360e6e85c6f38423360e6e434c4acffae2f15b70d7d26d60ba5e2e339b98a29a58af75339b98a29a58af75a116a5ff33dcbbc0edeb6cd41b6c866a4cfdc92b28b03daa4cfdc92b28b03daa1c7e73c7aa8b732fbf7c2d4efddd5577a3025e8957562658a3025e895756265899458213d6e8ef4c5444a9b72066aa2ecd012ba4f68e4562cd012ba4f68e4562"

func TestTable(t *testing.T) {
	want, _ := hex.DecodeString(fixture)
	var h v128
	h[0], h[1] = binary.LittleEndian.Uint64(want[224:]), binary.LittleEndian.Uint64(want[232:])
	got := gcmTable(h, false)
	if !bytes.Equal(got[:], want) {
		t.Fatalf("gcmTable:\n%x\n%x", got, want)
	}
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		var lens []int
		for n := 0; n < 16*18; n++ {
			lens = append(lens, n)
		}
		lens = append(lens, 16*18, 16*24+5, 1024, 4096+13)
		for _, n := range lens {
			k := n % 2
			up := (n + 15) &^ 15
			var h v128
			check.Fill(rng, h[:])
			tbl := gcmTable(h, true)
			rk := make([]uint32, 32)
			check.Fill(rng, rk)
			ctr, tag := check.New[[16]byte](k), check.New[[16]byte](k+1)
			check.Fill(rng, ctr[:])
			check.Fill(rng, tag[:])
			if n%4 == 1 { // the 32-bit counter wraps
				binary.BigEndian.PutUint32(ctr[12:], uint32(0xfffffffe-n%9))
			}
			src := check.Place[byte](k, up)[:n] // the official code reads the whole last block (the tag follows)
			check.Fill(rng, src[:up])
			dst := check.Place[byte](k+1, n)
			if n%3 == 0 {
				dst = src
			}
			c := rec.Case(im.Name, fmt.Sprint("blocks", min(up/16, 10), " part", n%16 != 0), tbl[:], src, ctr[:], tag[:], rk)
			ctr0 := *ctr
			im.Fn(tbl, dst, src, ctr, tag, rk)
			if *ctr != ctr0 {
				t.Fatalf("%s: n=%d: counter changed", im.Name, n)
			}
			c.Out(dst[:cap(dst)], tag[:])
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(2)
	var h v128
	check.Fill(rng, h[:])
	tbl := gcmTable(h, true)
	rk := make([]uint32, 32)
	check.Fill(rng, rk)
	var ctr, tag [16]byte
	for _, n := range []int{64, 1024 + 8, 16384} {
		src, dst := make([]byte, n+16), make([]byte, n+16)
		check.Bench(b, impls[:2], fmt.Sprint("n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(tbl, dst, src[:n], &ctr, &tag, rk)
			}
		})
	}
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
