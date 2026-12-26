//go:build arm64 || plan9_record

// Origin: refFast from dchest/siphash, blocks.go (CC0-1.0).

package siphash

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(d *digest, p []uint8)

// portRounds applies n SipRounds as printed in the SipHash paper.
func portRounds(v *[4]uint64, n int) {
	for ; n > 0; n-- {
		v[0] += v[1]
		v[2] += v[3]
		v[1] = bits.RotateLeft64(v[1], 13) ^ v[0]
		v[3] = bits.RotateLeft64(v[3], 16) ^ v[2]
		v[0] = bits.RotateLeft64(v[0], 32)
		v[2] += v[1]
		v[0] += v[3]
		v[1] = bits.RotateLeft64(v[1], 17) ^ v[2]
		v[3] = bits.RotateLeft64(v[3], 21) ^ v[0]
		v[2] = bits.RotateLeft64(v[2], 32)
	}
}

func refBlocks(d *digest, p []uint8) {
	v := [4]uint64{d.v0, d.v1, d.v2, d.v3}
	for ; len(p) >= 8; p = p[8:] {
		m := binary.LittleEndian.Uint64(p)
		v[3] ^= m
		portRounds(&v, 2)
		v[0] ^= m
	}
	d.v0, d.v1, d.v2, d.v3 = v[0], v[1], v[2], v[3]
}

// refFast is the unrolled generic Go code of the original package.
func refFast(d *digest, p []uint8) {
	v0, v1, v2, v3 := d.v0, d.v1, d.v2, d.v3
	for len(p) >= 8 {
		m := binary.LittleEndian.Uint64(p)
		p = p[8:]
		v3 ^= m

		v0 += v1
		v1 = bits.RotateLeft64(v1, 13)
		v1 ^= v0
		v0 = bits.RotateLeft64(v0, 32)
		v2 += v3
		v3 = bits.RotateLeft64(v3, 16)
		v3 ^= v2
		v0 += v3
		v3 = bits.RotateLeft64(v3, 21)
		v3 ^= v0
		v2 += v1
		v1 = bits.RotateLeft64(v1, 17)
		v1 ^= v2
		v2 = bits.RotateLeft64(v2, 32)

		v0 += v1
		v1 = bits.RotateLeft64(v1, 13)
		v1 ^= v0
		v0 = bits.RotateLeft64(v0, 32)
		v2 += v3
		v3 = bits.RotateLeft64(v3, 16)
		v3 ^= v2
		v0 += v3
		v3 = bits.RotateLeft64(v3, 21)
		v3 ^= v0
		v2 += v1
		v1 = bits.RotateLeft64(v1, 17)
		v1 ^= v2
		v2 = bits.RotateLeft64(v2, 32)

		v0 ^= m
	}
	d.v0, d.v1, d.v2, d.v3 = v0, v1, v2, v3
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(130, 255, 256, 257, 1000, 4096) {
			for k := 0; k < 6; k++ {
				p, d := golden.Place[byte](k, n), golden.New[digest](k)
				if k >= 4 {
					p = golden.Off[byte](2*k-5, n) // not aligned
				}
				golden.Fill(rng, p)
				*d = digest{v0: rng.Uint64(), v1: rng.Uint64(), v2: rng.Uint64(), v3: rng.Uint64(),
					k0: rng.Uint64(), k1: rng.Uint64(), nx: 5, size: 8, t: 77}
				golden.Fill(rng, d.x[:])
				if k == 2 {
					for i := range p {
						p[i] = 0xff
					}
					d.v0, d.v1, d.v2, d.v3 = ^uint64(0), 1, 1<<63, 0
				}
				want, fast := *d, *d
				refBlocks(&want, p)
				refFast(&fast, p)
				if fast != want {
					t.Fatalf("references disagree: n=%d %x and %x", n, fast, want)
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), p, d)
				im.Fn(d, p)
				if *d != want { // the fields behind v3 must not change
					t.Fatalf("%s n=%d k=%d: %x, want %x", im.Name, n, k, *d, want)
				}
				c.Out(d)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 16, 64, 1024, 65536} {
		p := make([]byte, n)
		golden.Fill(golden.NewRand(2), p)
		d := &digest{v0: 1, v1: 2, v2: 3, v3: 4}
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(d, p)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refFast(d, p)
			}
		})
	}
}
