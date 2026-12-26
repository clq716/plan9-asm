//go:build arm64 || plan9_record

// Origin: refPrecomputed and refGeneric from golang/crypto, blake2b/blake2b_generic.go (BSD-3-Clause).

package blake2b

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(h *[8]uint64, m *[16]uint64, c0, c1 uint64, flag uint64, rounds uint64)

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

// refF follows RFC 7693, section 3.2, with the round count of EIP-152.
func refF(h *[8]uint64, m *[16]uint64, c0, c1 uint64, flag uint64, rounds uint64) {
	var v [16]uint64
	copy(v[:8], h[:])
	copy(v[8:], refIV[:])
	v[12] ^= c0
	v[13] ^= c1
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
	for i := uint64(0); i < rounds; i++ {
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

// refPrecomputed and refGeneric are blake2b_generic.go of golang.org/x/crypto,
// the fastest plain Go version, with the round loop made
// variable. It is the baseline of the benchmark.
//
// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license.
var refPrecomputed = [10][16]byte{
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
}

func refGeneric(h *[8]uint64, m *[16]uint64, c0, c1 uint64, flag uint64, rounds uint64) {
	v0, v1, v2, v3, v4, v5, v6, v7 := h[0], h[1], h[2], h[3], h[4], h[5], h[6], h[7]
	v8, v9, v10, v11, v12, v13, v14, v15 := refIV[0], refIV[1], refIV[2], refIV[3], refIV[4], refIV[5], refIV[6], refIV[7]
	v12 ^= c0
	v13 ^= c1
	v14 ^= flag

	for i := 0; i < int(rounds); i++ {
		s := &(refPrecomputed[i%10])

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

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		run := func(group string, h *[8]uint64, m *[16]uint64, c0, c1, flag, rounds uint64) {
			t.Helper()
			want, generic := *h, *h
			refF(&want, m, c0, c1, flag, rounds)
			refGeneric(&generic, m, c0, c1, flag, rounds)
			if generic != want {
				t.Fatalf("%s: the two references disagree", group)
			}
			r := rec.Case(im.Name, group, h, m, c0, c1, flag, rounds)
			im.Fn(h, m, c0, c1, flag, rounds)
			if *h != want {
				t.Fatalf("%s %s rounds=%d: got %016x want %016x", im.Name, group, rounds, *h, want)
			}
			r.Out(h)
		}
		// h and m touch inaccessible pages.
		state := func(k int) (*[8]uint64, *[16]uint64) {
			h, m := golden.Place[uint64](k, 8), golden.Place[uint64](k+1, 16)
			golden.Fill(rng, h)
			golden.Fill(rng, m)
			return (*[8]uint64)(h), (*[16]uint64)(m)
		}
		// Every exit of the ten-round loop, in the first pass and later.
		for rounds := uint64(0); rounds <= 32; rounds++ {
			for k := 0; k < 4; k++ {
				h, m := state(k)
				flag := [...]uint64{0, ^uint64(0), 0, rng.Uint64()}[k]
				run(fmt.Sprint("rounds", rounds), h, m, rng.Uint64(), rng.Uint64(), flag, rounds)
			}
		}
		for k := 0; k < 4; k++ {
			h, m := state(k)
			run("long", h, m, rng.Uint64(), rng.Uint64(), 0, uint64(golden.Between(rng, 100, 400)))
		}
		for k := 0; k < 16; k++ {
			h, m := state(k)
			golden.FillEdge(rng, h[:])
			golden.FillEdge(rng, m[:])
			run("extremes", h, m, ^uint64(0), 1<<63, ^uint64(0), 12)
		}
		// A single one-bit in every message position pins down the schedule.
		for i := 0; i < 1024; i += 13 {
			h, m := state(i)
			*m = [16]uint64{}
			m[i/64] = 1 << (i % 64)
			run("onebit", h, m, 0, 0, 0, uint64(1+i%10))
		}
	})
}

// TestPortVector is the example of RFC 7693, appendix A: BLAKE2b-512("abc").
func TestPortVector(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		h, m := refIV, [16]uint64{0x636261}
		h[0] ^= 0x01010040
		im.Fn(&h, &m, 3, 0, ^uint64(0), 12)
		want := [8]uint64{
			0x0d4d1c983fa580ba, 0xe9f6129fb697276a, 0xb7c45a68142f214c, 0xd1a2ffdb6fbb124b,
			0x2d79ab2a39c5877d, 0x95cc3345ded552c2, 0x5a92f1dba88ad318, 0x239900d4ed8623b9,
		}
		if h != want {
			t.Fatalf("%s: got %016x want %016x", im.Name, h, want)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, rounds := range []uint64{1, 12, 100, 1000} {
		label := fmt.Sprint("rounds=", rounds)
		h, m := refIV, [16]uint64{0x636261}
		golden.Bench(b, impls, label, 128, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&h, &m, 3, 0, 0, rounds)
			}
		})
		golden.Ref(b, "go", label, 128, func(N int) {
			for i := 0; i < N; i++ {
				refGeneric(&h, &m, 3, 0, 0, rounds)
			}
		})
	}
}
