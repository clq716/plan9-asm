//go:build arm64 || plan9_record

// Origin: refPrecomputed and refGeneric from golang/crypto, blake2b/blake2b_generic.go (BSD-3-Clause).

package blake2b

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(h *[8]uint64, c *[2]uint64, flag uint64, blocks []byte)

var refIV = [8]uint64{
	0x6a09e667f3bcc908, 0xbb67ae8584caa73b, 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1,
	0x510e527fade682d1, 0x9b05688c2b3e6c1f, 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179,
}

// message schedule of RFC 7693, section 2.7
var refSigma = [10][16]uint8{
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
	{14, 10, 4, 8, 9, 15, 13, 6, 1, 12, 0, 2, 11, 7, 5, 3},
	{11, 8, 12, 0, 5, 2, 15, 13, 10, 14, 3, 6, 7, 1, 9, 4},
	{7, 9, 3, 1, 13, 12, 11, 14, 2, 6, 5, 10, 4, 0, 15, 8},
	{9, 0, 5, 7, 2, 4, 10, 15, 14, 1, 11, 12, 6, 8, 3, 13},
	{2, 12, 6, 10, 0, 11, 8, 3, 4, 13, 7, 5, 15, 14, 1, 9},
	{12, 5, 1, 15, 14, 13, 4, 10, 0, 7, 6, 3, 9, 2, 8, 11},
	{13, 11, 7, 14, 12, 1, 3, 9, 5, 0, 15, 4, 8, 6, 2, 10},
	{6, 15, 14, 9, 11, 3, 0, 8, 12, 2, 13, 7, 1, 4, 10, 5},
	{10, 2, 8, 4, 7, 6, 1, 5, 15, 11, 9, 14, 3, 12, 13, 0},
}

// refBlocks follows RFC 7693, section 3.
func refBlocks(h *[8]uint64, c *[2]uint64, flag uint64, blocks []byte) {
	for ; len(blocks) >= 128; blocks = blocks[128:] {
		var carry uint64
		c[0], carry = bits.Add64(c[0], 128, 0)
		c[1] += carry
		var m, v [16]uint64
		for i := range m {
			m[i] = binary.LittleEndian.Uint64(blocks[8*i:])
		}
		copy(v[:8], h[:])
		copy(v[8:], refIV[:])
		v[12] ^= c[0]
		v[13] ^= c[1]
		v[14] ^= flag
		g := func(a, b, c, d int, x, y uint64) {
			v[a] += v[b] + x
			v[d] = bits.RotateLeft64(v[d]^v[a], -32)
			v[c] += v[d]
			v[b] = bits.RotateLeft64(v[b]^v[c], -24)
			v[a] += v[b] + y
			v[d] = bits.RotateLeft64(v[d]^v[a], -16)
			v[c] += v[d]
			v[b] = bits.RotateLeft64(v[b]^v[c], -63)
		}
		for i := 0; i < 12; i++ {
			s := &refSigma[i%10]
			g(0, 4, 8, 12, m[s[0]], m[s[1]])
			g(1, 5, 9, 13, m[s[2]], m[s[3]])
			g(2, 6, 10, 14, m[s[4]], m[s[5]])
			g(3, 7, 11, 15, m[s[6]], m[s[7]])
			g(0, 5, 10, 15, m[s[8]], m[s[9]])
			g(1, 6, 11, 12, m[s[10]], m[s[11]])
			g(2, 7, 8, 13, m[s[12]], m[s[13]])
			g(3, 4, 9, 14, m[s[14]], m[s[15]])
		}
		for i := range h {
			h[i] ^= v[i] ^ v[i+8]
		}
	}
}

// refPrecomputed and refGeneric are blake2b_generic.go of golang.org/x/crypto,
// the fastest plain Go version. It is the baseline of the benchmark.
//
// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license.
var refPrecomputed = [12][16]byte{
	{0, 2, 4, 6, 1, 3, 5, 7, 8, 10, 12, 14, 9, 11, 13, 15},
	{14, 4, 9, 13, 10, 8, 15, 6, 1, 0, 11, 5, 12, 2, 7, 3},
	{11, 12, 5, 15, 8, 0, 2, 13, 10, 3, 7, 9, 14, 6, 1, 4},
	{7, 3, 13, 11, 9, 1, 12, 14, 2, 5, 4, 15, 6, 10, 0, 8},
	{9, 5, 2, 10, 0, 7, 4, 15, 14, 11, 6, 3, 1, 12, 8, 13},
	{2, 6, 0, 8, 12, 10, 11, 3, 4, 7, 15, 1, 13, 5, 14, 9},
	{12, 1, 14, 4, 5, 15, 13, 10, 0, 6, 9, 8, 7, 3, 2, 11},
	{13, 7, 12, 3, 11, 14, 1, 9, 5, 15, 8, 2, 0, 4, 6, 10},
	{6, 14, 11, 0, 15, 9, 3, 8, 12, 13, 1, 10, 2, 7, 4, 5},
	{10, 8, 7, 1, 2, 4, 6, 5, 15, 9, 3, 13, 11, 14, 12, 0},
	{0, 2, 4, 6, 1, 3, 5, 7, 8, 10, 12, 14, 9, 11, 13, 15}, // equal to the first
	{14, 4, 9, 13, 10, 8, 15, 6, 1, 0, 11, 5, 12, 2, 7, 3}, // equal to the second
}

func refGeneric(h *[8]uint64, c *[2]uint64, flag uint64, blocks []byte) {
	var m [16]uint64
	c0, c1 := c[0], c[1]

	for i := 0; i < len(blocks); {
		c0 += 128
		if c0 < 128 {
			c1++
		}

		v0, v1, v2, v3, v4, v5, v6, v7 := h[0], h[1], h[2], h[3], h[4], h[5], h[6], h[7]
		v8, v9, v10, v11, v12, v13, v14, v15 := refIV[0], refIV[1], refIV[2], refIV[3], refIV[4], refIV[5], refIV[6], refIV[7]
		v12 ^= c0
		v13 ^= c1
		v14 ^= flag

		for j := range m {
			m[j] = binary.LittleEndian.Uint64(blocks[i:])
			i += 8
		}

		for j := range refPrecomputed {
			s := &(refPrecomputed[j])

			v0 += m[s[0]]
			v0 += v4
			v12 ^= v0
			v12 = bits.RotateLeft64(v12, -32)
			v8 += v12
			v4 ^= v8
			v4 = bits.RotateLeft64(v4, -24)
			v1 += m[s[1]]
			v1 += v5
			v13 ^= v1
			v13 = bits.RotateLeft64(v13, -32)
			v9 += v13
			v5 ^= v9
			v5 = bits.RotateLeft64(v5, -24)
			v2 += m[s[2]]
			v2 += v6
			v14 ^= v2
			v14 = bits.RotateLeft64(v14, -32)
			v10 += v14
			v6 ^= v10
			v6 = bits.RotateLeft64(v6, -24)
			v3 += m[s[3]]
			v3 += v7
			v15 ^= v3
			v15 = bits.RotateLeft64(v15, -32)
			v11 += v15
			v7 ^= v11
			v7 = bits.RotateLeft64(v7, -24)

			v0 += m[s[4]]
			v0 += v4
			v12 ^= v0
			v12 = bits.RotateLeft64(v12, -16)
			v8 += v12
			v4 ^= v8
			v4 = bits.RotateLeft64(v4, -63)
			v1 += m[s[5]]
			v1 += v5
			v13 ^= v1
			v13 = bits.RotateLeft64(v13, -16)
			v9 += v13
			v5 ^= v9
			v5 = bits.RotateLeft64(v5, -63)
			v2 += m[s[6]]
			v2 += v6
			v14 ^= v2
			v14 = bits.RotateLeft64(v14, -16)
			v10 += v14
			v6 ^= v10
			v6 = bits.RotateLeft64(v6, -63)
			v3 += m[s[7]]
			v3 += v7
			v15 ^= v3
			v15 = bits.RotateLeft64(v15, -16)
			v11 += v15
			v7 ^= v11
			v7 = bits.RotateLeft64(v7, -63)

			v0 += m[s[8]]
			v0 += v5
			v15 ^= v0
			v15 = bits.RotateLeft64(v15, -32)
			v10 += v15
			v5 ^= v10
			v5 = bits.RotateLeft64(v5, -24)
			v1 += m[s[9]]
			v1 += v6
			v12 ^= v1
			v12 = bits.RotateLeft64(v12, -32)
			v11 += v12
			v6 ^= v11
			v6 = bits.RotateLeft64(v6, -24)
			v2 += m[s[10]]
			v2 += v7
			v13 ^= v2
			v13 = bits.RotateLeft64(v13, -32)
			v8 += v13
			v7 ^= v8
			v7 = bits.RotateLeft64(v7, -24)
			v3 += m[s[11]]
			v3 += v4
			v14 ^= v3
			v14 = bits.RotateLeft64(v14, -32)
			v9 += v14
			v4 ^= v9
			v4 = bits.RotateLeft64(v4, -24)

			v0 += m[s[12]]
			v0 += v5
			v15 ^= v0
			v15 = bits.RotateLeft64(v15, -16)
			v10 += v15
			v5 ^= v10
			v5 = bits.RotateLeft64(v5, -63)
			v1 += m[s[13]]
			v1 += v6
			v12 ^= v1
			v12 = bits.RotateLeft64(v12, -16)
			v11 += v12
			v6 ^= v11
			v6 = bits.RotateLeft64(v6, -63)
			v2 += m[s[14]]
			v2 += v7
			v13 ^= v2
			v13 = bits.RotateLeft64(v13, -16)
			v8 += v13
			v7 ^= v8
			v7 = bits.RotateLeft64(v7, -63)
			v3 += m[s[15]]
			v3 += v4
			v14 ^= v3
			v14 = bits.RotateLeft64(v14, -16)
			v9 += v14
			v4 ^= v9
			v4 = bits.RotateLeft64(v4, -63)

		}

		h[0] ^= v0 ^ v8
		h[1] ^= v1 ^ v9
		h[2] ^= v2 ^ v10
		h[3] ^= v3 ^ v11
		h[4] ^= v4 ^ v12
		h[5] ^= v5 ^ v13
		h[6] ^= v6 ^ v14
		h[7] ^= v7 ^ v15
	}
	c[0], c[1] = c0, c1
}

func portCase(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, h *[8]uint64, c *[2]uint64, flag uint64, blocks []byte) {
	t.Helper()
	wh, wc := *h, *c
	refBlocks(&wh, &wc, flag, blocks)
	gh, gc := *h, *c
	refGeneric(&gh, &gc, flag, blocks)
	if gh != wh || gc != wc {
		t.Fatalf("%s: the two references disagree", group)
	}
	r := rec.Case(im.Name, group, h, c, flag, blocks)
	im.Fn(h, c, flag, blocks)
	if *h != wh || *c != wc {
		t.Fatalf("%s %s: got h=%016x c=%016x want h=%016x c=%016x", im.Name, group, *h, *c, wh, wc)
	}
	r.Out(h, c)
}

// portState returns a random h and c, both next to inaccessible pages. The low
// counter word stays below 2^62; see TestPortLargeCounter for the reason.
func portState(rng *rand.Rand, k int) (*[8]uint64, *[2]uint64) {
	h, c := golden.Place[uint64](k, 8), golden.Place[uint64](k, 2)
	golden.Fill(rng, h)
	golden.Fill(rng, c)
	c[0] >>= 2
	return (*[8]uint64)(h), (*[2]uint64)(c)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, nb := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 16, 17, 33} {
			for k := 0; k < 8; k++ {
				h, c := portState(rng, k)
				blocks := golden.Place[byte](k, 128*nb)
				golden.Fill(rng, blocks)
				flag := [...]uint64{0, ^uint64(0), 0, rng.Uint64()}[k%4]
				portCase(t, rec, im, fmt.Sprint("blocks", nb), h, c, flag, blocks)
			}
		}
		// The byte counter carries from the low into the high word in the first
		// block. No block may leave the low word at 2^63 or more.
		for _, lo := range []uint64{0, 1, 1<<63 - 385, 1<<64 - 128, 1<<64 - 127, 1<<64 - 1} {
			for i, hi := range []uint64{0, 1, 1<<63 - 1, 1<<64 - 1} {
				h, c := portState(rng, i)
				c[0], c[1] = lo, hi
				blocks := golden.Place[byte](i, 128*3)
				golden.Fill(rng, blocks)
				portCase(t, rec, im, fmt.Sprintf("counter%016x", lo), h, c, 0, blocks)
			}
		}
		for k := 0; k < 16; k++ {
			h, c := portState(rng, k)
			blocks := golden.Place[byte](k, 128*2)
			golden.FillEdge(rng, h[:])
			golden.FillEdge(rng, blocks)
			portCase(t, rec, im, "extremes", h, c, ^uint64(0), blocks)
		}
		// A single one-bit in every message position pins down the schedule.
		for i := 0; i < 1024; i += 13 {
			h, c := portState(rng, i)
			blocks := golden.Place[byte](i, 128)
			clear(blocks)
			blocks[i/8] = 1 << (i % 8)
			portCase(t, rec, im, "onebit", h, c, 0, blocks)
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
			{nil, "786a02f742015903c6c6fd852552d272912f4740e15847618a86e217f71f5419d25e1031afee585313896444934eb04b903a685b1448b755d56f701afe9be2ce"},
			{[]byte("abc"), "ba80a53f981c4d0d6a2797b69f12f6e94c212f14685ac4b74b12bb6fdbffa2d17d87c5392aab792dc252d5de4533cc9518d38aa8dbf1925ab92386edd4009923"}, // RFC 7693, appendix A
		} {
			h, c := refIV, [2]uint64{}
			h[0] ^= 0x01010040
			var last [128]byte
			copy(last[:], v.msg)
			// The final block counts only its message bytes.
			c[0], c[1] = uint64(len(v.msg))-128, ^uint64(0)
			im.Fn(&h, &c, ^uint64(0), last[:])
			var out [64]byte
			for i, x := range h {
				binary.LittleEndian.PutUint64(out[8*i:], x)
			}
			if got := hex.EncodeToString(out[:]); got != v.want {
				t.Fatalf("%s: BLAKE2b-512(%q) = %s, want %s", im.Name, v.msg, got, v.want)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, nb := range []int{1, 4, 16, 128} {
		n := 128 * nb
		blocks, label := make([]byte, n), fmt.Sprint("n=", n)
		h, c := refIV, [2]uint64{}
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&h, &c, 0, blocks)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refGeneric(&h, &c, 0, blocks)
			}
		})
	}
}
