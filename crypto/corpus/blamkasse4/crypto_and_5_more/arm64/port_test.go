//go:build arm64 || plan9_record

// Origin: refGeneric and refBlamkaGeneric from golang/crypto, argon2/blamka_generic.go (BSD-3-Clause).

package argon2

import (
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(b *block)

// refBlamka follows RFC 9106, section 3.6.
func refBlamka(b *block) {
	g := func(p *[16]*uint64, a, b, c, d int) {
		f := func(x, y *uint64) { *x += *y + 2*(*x&0xffffffff)*(*y&0xffffffff) }
		r := func(x, y *uint64, n int) { *x = bits.RotateLeft64(*x^*y, -n) }
		f(p[a], p[b])
		r(p[d], p[a], 32)
		f(p[c], p[d])
		r(p[b], p[c], 24)
		f(p[a], p[b])
		r(p[d], p[a], 16)
		f(p[c], p[d])
		r(p[b], p[c], 63)
	}
	permute := func(p *[16]*uint64) {
		for i := 0; i < 4; i++ {
			g(p, i, 4+i, 8+i, 12+i)
		}
		for i := 0; i < 4; i++ {
			g(p, i, 4+(i+1)%4, 8+(i+2)%4, 12+(i+3)%4)
		}
	}
	// The block is an 8x8 matrix of 16-byte registers.
	for row := 0; row < 8; row++ {
		var p [16]*uint64
		for i := range p {
			p[i] = &b[16*row+i]
		}
		permute(&p)
	}
	for col := 0; col < 8; col++ {
		var p [16]*uint64
		for i := range p {
			p[i] = &b[16*(i/2)+2*col+i%2]
		}
		permute(&p)
	}
}

// refGeneric and refBlamkaGeneric are processBlockGeneric (for one block, in
// place) and blamkaGeneric from blamka_generic.go of golang.org/x/crypto/argon2,
// the fastest plain Go version. It is the baseline of the benchmark.
//
// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license.
func refGeneric(t *block) {
	for i := 0; i < len(t); i += 16 {
		refBlamkaGeneric(
			&t[i+0], &t[i+1], &t[i+2], &t[i+3],
			&t[i+4], &t[i+5], &t[i+6], &t[i+7],
			&t[i+8], &t[i+9], &t[i+10], &t[i+11],
			&t[i+12], &t[i+13], &t[i+14], &t[i+15],
		)
	}
	for i := 0; i < len(t)/8; i += 2 {
		refBlamkaGeneric(
			&t[i], &t[i+1], &t[16+i], &t[16+i+1],
			&t[32+i], &t[32+i+1], &t[48+i], &t[48+i+1],
			&t[64+i], &t[64+i+1], &t[80+i], &t[80+i+1],
			&t[96+i], &t[96+i+1], &t[112+i], &t[112+i+1],
		)
	}
}

func refBlamkaGeneric(t00, t01, t02, t03, t04, t05, t06, t07, t08, t09, t10, t11, t12, t13, t14, t15 *uint64) {
	v00, v01, v02, v03 := *t00, *t01, *t02, *t03
	v04, v05, v06, v07 := *t04, *t05, *t06, *t07
	v08, v09, v10, v11 := *t08, *t09, *t10, *t11
	v12, v13, v14, v15 := *t12, *t13, *t14, *t15

	v00 += v04 + 2*uint64(uint32(v00))*uint64(uint32(v04))
	v12 ^= v00
	v12 = v12>>32 | v12<<32
	v08 += v12 + 2*uint64(uint32(v08))*uint64(uint32(v12))
	v04 ^= v08
	v04 = v04>>24 | v04<<40

	v00 += v04 + 2*uint64(uint32(v00))*uint64(uint32(v04))
	v12 ^= v00
	v12 = v12>>16 | v12<<48
	v08 += v12 + 2*uint64(uint32(v08))*uint64(uint32(v12))
	v04 ^= v08
	v04 = v04>>63 | v04<<1

	v01 += v05 + 2*uint64(uint32(v01))*uint64(uint32(v05))
	v13 ^= v01
	v13 = v13>>32 | v13<<32
	v09 += v13 + 2*uint64(uint32(v09))*uint64(uint32(v13))
	v05 ^= v09
	v05 = v05>>24 | v05<<40

	v01 += v05 + 2*uint64(uint32(v01))*uint64(uint32(v05))
	v13 ^= v01
	v13 = v13>>16 | v13<<48
	v09 += v13 + 2*uint64(uint32(v09))*uint64(uint32(v13))
	v05 ^= v09
	v05 = v05>>63 | v05<<1

	v02 += v06 + 2*uint64(uint32(v02))*uint64(uint32(v06))
	v14 ^= v02
	v14 = v14>>32 | v14<<32
	v10 += v14 + 2*uint64(uint32(v10))*uint64(uint32(v14))
	v06 ^= v10
	v06 = v06>>24 | v06<<40

	v02 += v06 + 2*uint64(uint32(v02))*uint64(uint32(v06))
	v14 ^= v02
	v14 = v14>>16 | v14<<48
	v10 += v14 + 2*uint64(uint32(v10))*uint64(uint32(v14))
	v06 ^= v10
	v06 = v06>>63 | v06<<1

	v03 += v07 + 2*uint64(uint32(v03))*uint64(uint32(v07))
	v15 ^= v03
	v15 = v15>>32 | v15<<32
	v11 += v15 + 2*uint64(uint32(v11))*uint64(uint32(v15))
	v07 ^= v11
	v07 = v07>>24 | v07<<40

	v03 += v07 + 2*uint64(uint32(v03))*uint64(uint32(v07))
	v15 ^= v03
	v15 = v15>>16 | v15<<48
	v11 += v15 + 2*uint64(uint32(v11))*uint64(uint32(v15))
	v07 ^= v11
	v07 = v07>>63 | v07<<1

	v00 += v05 + 2*uint64(uint32(v00))*uint64(uint32(v05))
	v15 ^= v00
	v15 = v15>>32 | v15<<32
	v10 += v15 + 2*uint64(uint32(v10))*uint64(uint32(v15))
	v05 ^= v10
	v05 = v05>>24 | v05<<40

	v00 += v05 + 2*uint64(uint32(v00))*uint64(uint32(v05))
	v15 ^= v00
	v15 = v15>>16 | v15<<48
	v10 += v15 + 2*uint64(uint32(v10))*uint64(uint32(v15))
	v05 ^= v10
	v05 = v05>>63 | v05<<1

	v01 += v06 + 2*uint64(uint32(v01))*uint64(uint32(v06))
	v12 ^= v01
	v12 = v12>>32 | v12<<32
	v11 += v12 + 2*uint64(uint32(v11))*uint64(uint32(v12))
	v06 ^= v11
	v06 = v06>>24 | v06<<40

	v01 += v06 + 2*uint64(uint32(v01))*uint64(uint32(v06))
	v12 ^= v01
	v12 = v12>>16 | v12<<48
	v11 += v12 + 2*uint64(uint32(v11))*uint64(uint32(v12))
	v06 ^= v11
	v06 = v06>>63 | v06<<1

	v02 += v07 + 2*uint64(uint32(v02))*uint64(uint32(v07))
	v13 ^= v02
	v13 = v13>>32 | v13<<32
	v08 += v13 + 2*uint64(uint32(v08))*uint64(uint32(v13))
	v07 ^= v08
	v07 = v07>>24 | v07<<40

	v02 += v07 + 2*uint64(uint32(v02))*uint64(uint32(v07))
	v13 ^= v02
	v13 = v13>>16 | v13<<48
	v08 += v13 + 2*uint64(uint32(v08))*uint64(uint32(v13))
	v07 ^= v08
	v07 = v07>>63 | v07<<1

	v03 += v04 + 2*uint64(uint32(v03))*uint64(uint32(v04))
	v14 ^= v03
	v14 = v14>>32 | v14<<32
	v09 += v14 + 2*uint64(uint32(v09))*uint64(uint32(v14))
	v04 ^= v09
	v04 = v04>>24 | v04<<40

	v03 += v04 + 2*uint64(uint32(v03))*uint64(uint32(v04))
	v14 ^= v03
	v14 = v14>>16 | v14<<48
	v09 += v14 + 2*uint64(uint32(v09))*uint64(uint32(v14))
	v04 ^= v09
	v04 = v04>>63 | v04<<1

	*t00, *t01, *t02, *t03 = v00, v01, v02, v03
	*t04, *t05, *t06, *t07 = v04, v05, v06, v07
	*t08, *t09, *t10, *t11 = v08, v09, v10, v11
	*t12, *t13, *t14, *t15 = v12, v13, v14, v15
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		run := func(group string, b *block) {
			t.Helper()
			want, generic := *b, *b
			refBlamka(&want)
			refGeneric(&generic)
			if generic != want {
				t.Fatalf("%s: the two references disagree", group)
			}
			r := rec.Case(im.Name, group, b)
			im.Fn(b)
			if d := golden.Diff(b[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			r.Out(b)
		}
		// The block touches an inaccessible page at its end or start.
		for k := 0; k < 20; k++ {
			b := golden.New[block](k)
			golden.Fill(rng, b[:])
			run("random", b)
		}
		// 0, 1, -1, 2^63 and the like: products of all-ones low halves.
		for k := 0; k < 20; k++ {
			b := golden.New[block](k)
			golden.FillEdge(rng, b[:])
			run("edge", b)
		}
		for k, x := range []uint64{0, 1, 0xffffffff, 1 << 32, ^uint64(0), 1 << 63} {
			b := golden.New[block](k)
			for i := range b {
				b[i] = x
			}
			run("constant", b)
		}
		// A single bit must spread exactly as in the reference.
		for i := 0; i < 128; i += 3 {
			b := golden.New[block](i)
			clear(b[:])
			b[i] = 1 << (rng.Uint64() % 64)
			run("onebit", b)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	p := new(block)
	golden.Fill(golden.NewRand(1), p[:])
	golden.Bench(b, impls, "block", 1024, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(p)
		}
	})
	golden.Ref(b, "go", "block", 1024, func(N int) {
		for i := 0; i < N; i++ {
			refGeneric(p)
		}
	})
}
