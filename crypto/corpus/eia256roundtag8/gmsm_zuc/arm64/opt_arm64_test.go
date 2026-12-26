package zuc

import (
	"fmt"
	"testing"

	upstream "plan9asm/crypto/corpus/eia256roundtag8/gmsm_zuc/arm64/upstream"
	"plan9asm/crypto/internal/check"
)

type optFn = func(t *uint32, keyStream *uint32, p *byte)

var impls = []check.Impl[optFn]{
	{Name: "official", Need: "pmull", Fn: check.Cast[optFn](upstream.OfficialEia256RoundTag8)},
	{Name: "opt", Need: "pmull", Fn: eia256RoundTag8},
}

const tagWords = 2

// ref is the definition (gmsm's blockGeneric, block256Generic): for every set
// bit i of the 128 message bits, the tag gets the keystream bits i, i+1, ...;
// then the last four keystream words move to the front.
func ref(t []uint32, ks []uint32, p []byte) {
	bit := func(n int) uint32 { return ks[n/32] >> (31 - n%32) & 1 }
	for i := 0; i < 128; i++ {
		if p[i/8]>>(7-i%8)&1 == 0 {
			continue
		}
		for w := 0; w < tagWords; w++ {
			var x uint32
			for b := 0; b < 32; b++ {
				x = x<<1 | bit(i+32*w+b)
			}
			t[w] ^= x
		}
	}
	copy(ks[:4], ks[4:8])
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := 0; k < 64; k++ {
			tag := check.Place[uint32](k, tagWords)
			ks := check.Place[uint32](k+1, 8)
			p := check.Place[byte](k, 16)
			check.Fill(rng, tag)
			check.Fill(rng, ks)
			check.Fill(rng, p)
			switch k % 8 {
			case 1:
				check.FillEdge(rng, p)
			case 2:
				check.FillEdge(rng, ks)
			case 3: // one message bit
				clear(p)
				p[k/8%16] = 0x80 >> (k % 8)
			case 4:
				for i := range p {
					p[i] = 0xff
				}
			}
			wantT, wantK := append([]uint32(nil), tag...), append([]uint32(nil), ks...)
			ref(wantT, wantK, p)
			c := rec.Case(im.Name, fmt.Sprint("kind", k%8), tag, ks, p)
			im.Fn(&tag[0], &ks[0], &p[0])
			if fmt.Sprint(tag, ks) != fmt.Sprint(wantT, wantK) {
				t.Fatalf("%s: case %d: tag %x ks %x, want %x %x", im.Name, k, tag, ks, wantT, wantK)
			}
			c.Out(tag, ks)
		}
	})
}

// As gmsm calls it: the next four keystream words are written before each call.
func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(2)
	tag := make([]uint32, tagWords)
	ks := make([]uint32, 8)
	p := make([]byte, 1024)
	check.Fill(rng, ks)
	check.Fill(rng, p)
	check.Bench(b, impls, "chunk", 16, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			nextWords(ks[4:], uint32(i))
			fn(&tag[0], &ks[0], &p[16*(i&63)])
		}
	})
	check.Bench(b, impls, "same", 16, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&tag[0], &ks[0], &p[0])
		}
	})
}

// nextWords stands for gmsm's genKeyStreamAsm, which stores the words one by one.
//
//go:noinline
func nextWords(k []uint32, x uint32) {
	k[0] = x
	k[1] = x ^ 0x9e3779b9
	k[2] = x + 0x7f4a7c15
	k[3] = x * 0x85ebca6b
}
