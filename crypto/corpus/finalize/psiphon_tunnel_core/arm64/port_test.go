//go:build arm64 || plan9_record

// Origin: refFast from dchest/siphash, blocks.go (CC0-1.0).

package siphash

import (
	"encoding/binary"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(d *digest) uint64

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

func refFinalize(d *digest) uint64 {
	m := binary.LittleEndian.Uint64(d.x[:])
	v := [4]uint64{d.v0, d.v1, d.v2, d.v3 ^ m}
	portRounds(&v, 2)
	v[0] ^= m
	v[2] ^= 0xff
	portRounds(&v, 4)
	return v[0] ^ v[1] ^ v[2] ^ v[3]
}

// refFast is the unrolled generic Go code of the original package.
//
//go:noinline
func refFast(d *digest) uint64 {
	v0, v1, v2, v3 := d.v0, d.v1, d.v2, d.v3
	m := binary.LittleEndian.Uint64(d.x[:])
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
	v2 ^= 0xff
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

	return v0 ^ v1 ^ v2 ^ v3
}

// portEdge are state and message words with carries through all bits.
var portEdge = [6]uint64{0, 1, ^uint64(0), 1 << 63, 0x7fffffffffffffff, 0x00000000ffffffff}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for k := 0; k < 200; k++ {
			d := golden.New[digest](k)
			*d = digest{v0: rng.Uint64(), v1: rng.Uint64(), v2: rng.Uint64(), v3: rng.Uint64(),
				k0: rng.Uint64(), k1: rng.Uint64(), nx: 5, size: 8, t: 77}
			golden.Fill(rng, d.x[:])
			if k%4 == 3 {
				w := func() uint64 { return portEdge[rng.Uint32()%6] }
				d.v0, d.v1, d.v2, d.v3 = w(), w(), w(), w()
				binary.LittleEndian.PutUint64(d.x[:], w())
			}
			before, fast := *d, *d
			want := refFinalize(d)
			if got := refFast(&fast); got != want {
				t.Fatalf("references disagree: %#x and %#x", got, want)
			}
			c := rec.Case(im.Name, "finalize", d)
			got := im.Fn(d)
			if got != want {
				t.Fatalf("%s k=%d: %#x, want %#x", im.Name, k, got, want)
			}
			if *d != before {
				t.Fatalf("%s k=%d: the digest was modified", im.Name, k)
			}
			c.Out(got)
		}
	})
}

var portSink uint64

func BenchmarkPort(b *testing.B) {
	d := &digest{v0: 1, v1: 2, v2: 3, v3: 4}
	golden.Bench(b, impls, "n=8", 8, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn(d)
		}
	})
	golden.Ref(b, "go", "n=8", 8, func(N int) {
		for i := 0; i < N; i++ {
			portSink += refFast(d)
		}
	})
}
