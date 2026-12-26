//go:build arm64 || plan9_record

package siphash

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(k0, k1 uint64, b []byte) uint64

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

// refHash follows the SipHash paper.
func refHash(k0, k1 uint64, b []byte) uint64 {
	msg := append([]byte(nil), b...)
	for len(msg)%8 != 7 {
		msg = append(msg, 0)
	}
	msg = append(msg, byte(len(b)))
	v := [4]uint64{k0 ^ 0x736f6d6570736575, k1 ^ 0x646f72616e646f6d, k0 ^ 0x6c7967656e657261, k1 ^ 0x7465646279746573}

	for ; len(msg) > 0; msg = msg[8:] {
		m := binary.LittleEndian.Uint64(msg)
		v[3] ^= m
		portRounds(&v, 2)
		v[0] ^= m
	}
	v[2] ^= 0xff
	portRounds(&v, 4)
	return v[0] ^ v[1] ^ v[2] ^ v[3]
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// The length enters the hash modulo 256.
		for _, n := range golden.Lens(130, 255, 256, 257, 511, 1000, 4096) {
			for k := 0; k < 6; k++ {
				b := golden.Place[byte](k, n)
				if k >= 4 {
					b = golden.Off[byte](2*k-5, n) // not aligned
				}
				golden.Fill(rng, b)
				k0, k1 := rng.Uint64(), rng.Uint64()
				if k == 2 {
					for i := range b {
						b[i] = 0xff
					}
					k0, k1 = ^uint64(0), 0
				}
				want := refHash(k0, k1, b)
				if got := refFast(k0, k1, b); got != want {
					t.Fatalf("references disagree at n=%d: %#x and %#x", n, got, want)
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), b, k0, k1)
				got := im.Fn(k0, k1, b)
				if got != want {
					t.Fatalf("%s n=%d k=%d: %#x, want %#x", im.Name, n, k, got, want)
				}
				c.Out(got)
			}
		}
	})
}

// portKnown are the outputs of the SipHash reference code for the key 00 01 ..
// 0f and the inputs 00 01 .. of 0 to 63 bytes, taken from the original's test.
var portKnown = [64]uint64{
	0x726fdb47dd0e0e31, 0x74f839c593dc67fd, 0x0d6c8009d9a94f5a, 0x85676696d7fb7e2d,
	0xcf2794e0277187b7, 0x18765564cd99a68d, 0xcbc9466e58fee3ce, 0xab0200f58b01d137,
	0x93f5f5799a932462, 0x9e0082df0ba9e4b0, 0x7a5dbbc594ddb9f3, 0xf4b32f46226bada7,
	0x751e8fbc860ee5fb, 0x14ea5627c0843d90, 0xf723ca908e7af2ee, 0xa129ca6149be45e5,
	0x3f2acc7f57c29bdb, 0x699ae9f52cbe4794, 0x4bc1b3f0968dd39c, 0xbb6dc91da77961bd,
	0xbed65cf21aa2ee98, 0xd0f2cbb02e3b67c7, 0x93536795e3a33e88, 0xa80c038ccd5ccec8,
	0xb8ad50c6f649af94, 0xbce192de8a85b8ea, 0x17d835b85bbb15f3, 0x2f2e6163076bcfad,
	0xde4daaaca71dc9a5, 0xa6a2506687956571, 0xad87a3535c49ef28, 0x32d892fad841c342,
	0x7127512f72f27cce, 0xa7f32346f95978e3, 0x12e0b01abb051238, 0x15e034d40fa197ae,
	0x314dffbe0815a3b4, 0x027990f029623981, 0xcadcd4e59ef40c4d, 0x9abfd8766a33735c,
	0x0e3ea96b5304a7d0, 0xad0c42d6fc585992, 0x187306c89bc215a9, 0xd4a60abcf3792b95,
	0xf935451de4f21df2, 0xa9538f0419755787, 0xdb9acddff56ca510, 0xd06c98cd5c0975eb,
	0xe612a3cb9ecba951, 0xc766e62cfcadaf96, 0xee64435a9752fe72, 0xa192d576b245165a,
	0x0a8787bf8ecb74b2, 0x81b3e73d20b49b6f, 0x7fa8220ba3b2ecea, 0x245731c13ca42499,
	0xb78dbfaf3a8d83bd, 0xea1ad565322a1a0b, 0x60e61c23a3795013, 0x6606d7e446282b93,
	0x6ca4ecb15c5f91e1, 0x9f626da15c9625f3, 0xe51b38608ef25f57, 0x958a324ceb064572,
}

func TestKnown(t *testing.T) {
	var in [64]byte
	for i := range in {
		in[i] = byte(i)
	}
	k0, k1 := binary.LittleEndian.Uint64(in[0:]), binary.LittleEndian.Uint64(in[8:])
	check := func(name string, fn portFn) {
		for n, want := range portKnown {
			if got := fn(k0, k1, in[:n]); got != want {
				t.Fatalf("%s n=%d: %#x, want %#x", name, n, got, want)
			}
		}
	}
	check("reference", refHash)
	golden.Each(t, impls, func(im golden.Impl[portFn]) { check(im.Name, im.Fn) })
}

var portSink uint64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 7, 8, 20, 64, 1024, 65536} {
		p := make([]byte, n)
		golden.Fill(golden.NewRand(2), p)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(1, 2, p)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refFast(1, 2, p)
			}
		})
	}
}
