package sm4

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"testing"

	upstream "plan9asm/crypto/corpus/gcmsm4data/gmsm_sm4/arm64/upstream"
	"plan9asm/crypto/internal/check"
)

type optFn = func(productTable *[256]byte, data []byte, T *[16]byte)

var impls = []check.Impl[optFn]{
	{Name: "official", Need: "pmull", Fn: check.Cast[optFn](upstream.OfficialGcmSm4Data)},
	{Name: "opt", Need: "pmull", Fn: gcmSm4Data},
}

// The table of gmsm's gcmSm4Init for key 0123456789abcdeffedcba9876543210 and
// known tags (corpus/gcmsm4data/gmsm_sm4/upstream/function_test.go, from gmsm, MIT); on
// arm64 the halves of the tag are swapped.
const fixture = "6cc6398a88e02616efe02875211f104b832611ffa9ff365d832611ffa9ff365db850c2b3d6faa702d1990739ba1568a769c9c58a6cefcfa569c9c58a6cefcfa5b1a41462debd1b00c465caca557f2b7275c1dea88bc2307275c1dea88bc230720030ab912a73b71c85f658150945b97285c6f38423360e6e85c6f38423360e6e434c4acffae2f15b70d7d26d60ba5e2e339b98a29a58af75339b98a29a58af75a116a5ff33dcbbc0edeb6cd41b6c866a4cfdc92b28b03daa4cfdc92b28b03daa1c7e73c7aa8b732fbf7c2d4efddd5577a3025e8957562658a3025e895756265899458213d6e8ef4c5444a9b72066aa2ecd012ba4f68e4562cd012ba4f68e4562"

var kat = []struct{ data, tag string }{
	{"0011223344", "cba6277fe86f77f0beaee7cfcc070ce3"},
	{"0011223344556677", "5c1e39152a60373206429500f46307ab"},
	{"00112233445566778899aabbcc", "fbc2cc78233a961e5a4a7c3857b3555b"},
	{"00112233445566778899aabbccddee", "88b0cc70629c078a509022aa65f86b7c"},
	{"00112233445566778899aabbccddeeff", "754d38a7313888cd78560f3843d85a78"},
	{"00112233445566778899aabbccddeeffffeeddcc", "f6e9260fe2eb449dfb2fc41f1656d343"},
	{"00112233445566778899aabbccddeeffffeeddccbbaa9988", "1980cf5e951871d1c67dec854c3c4a36"},
	{"00112233445566778899aabbccddeeffffeeddccbbaa9988776655443322", "4c915ceb9f538cb3b1af8418fad29a8c"},
	{"00112233445566778899aabbccddeeffffeeddccbbaa99887766554433221100", "e64ce79d106f9332719b5dd3e0183691"},
	{"00112233445566778899aabbccddeeffffeeddccbbaa99887766554433221100000102030405060708090a0b0c0d0e0f0f0e0d0c0b0a0908070605040302010007060504030201000f0e0d0c0b0a090808090a0b0c0d0e0f00010203040506077766554433221100ffeeddccbbaa99888899aabbccddeeff0011223344556677", "87cf9025f5b41394d2d1f339bd00c4d2"},
	{"00112233445566778899aabbccddeeffffeeddccbbaa99887766554433221100000102030405060708090a0b0c0d0e0f0f0e0d0c0b0a0908070605040302010007060504030201000f0e0d0c0b0a090808090a0b0c0d0e0f00010203040506077766554433221100ffeeddccbbaa99888899aabbccddeeff00112233445566778899aabbccddeeffffeeddccbbaa99887766554433221100000102030405060708090a0b", "4389ecf6c52b8496f9bd488c74b76d0a"},
}

func TestTable(t *testing.T) {
	want, _ := hex.DecodeString(fixture)
	var h v128
	h[0], h[1] = binary.LittleEndian.Uint64(want[224:]), binary.LittleEndian.Uint64(want[232:])
	got := gcmTable(h, false)
	if !bytes.Equal(got[:], want) {
		t.Fatalf("gcmTable:\n%x\n%x", got, want)
	}
}

func TestKnownAnswer(t *testing.T) {
	check.Each(t, impls, func(im check.Impl[optFn]) {
		tbl := new([256]byte)
		x, _ := hex.DecodeString(fixture)
		copy(tbl[:], x)
		for i, c := range kat {
			data, _ := hex.DecodeString(c.data)
			p, _ := hex.DecodeString(c.tag)
			var want, got [16]byte
			copy(want[:8], p[8:])
			copy(want[8:], p[:8])
			im.Fn(tbl, data, &got)
			if got != want {
				t.Fatalf("%s: case %d: %x, want %x", im.Name, i, got, want)
			}
		}
	})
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
			var h v128
			check.Fill(rng, h[:])
			tbl := gcmTable(h, true)
			data := check.Place[byte](k, n)
			check.Fill(rng, data)
			tag := check.New[[16]byte](k + 1)
			check.Fill(rng, tag[:]) // not used by the function
			c := rec.Case(im.Name, fmt.Sprint("blocks", min(n/16, 9), " part", n%16 != 0), tbl[:], data)
			im.Fn(tbl, data, tag)
			c.Out(tag[:])
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(2)
	var h v128
	check.Fill(rng, h[:])
	tbl := gcmTable(h, true)
	var tag [16]byte
	for _, n := range []int{13, 20, 60, 256} {
		data := make([]byte, n)
		check.Fill(rng, data)
		check.Bench(b, impls, fmt.Sprint("n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(tbl, data, &tag)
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
