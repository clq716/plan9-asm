//go:build arm64 || plan9_record

package sha1

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha512"
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(*digest, []byte)

var portIV = [5]uint32{0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0}

// refBlock follows the definition in FIPS 180-4, section 6.1.2.
func refBlock(h *[5]uint32, p []byte) {
	var w [80]uint32
	for ; len(p) >= 64; p = p[64:] {
		for i := 0; i < 16; i++ {
			w[i] = binary.BigEndian.Uint32(p[4*i:])
		}
		for i := 16; i < 80; i++ {
			w[i] = bits.RotateLeft32(w[i-3]^w[i-8]^w[i-14]^w[i-16], 1)
		}
		a, b, c, d, e := h[0], h[1], h[2], h[3], h[4]
		for i := 0; i < 20; i++ {
			t := bits.RotateLeft32(a, 5) + (b&c | ^b&d) + e + w[i] + 0x5a827999
			a, b, c, d, e = t, a, bits.RotateLeft32(b, 30), c, d
		}
		for i := 20; i < 40; i++ {
			t := bits.RotateLeft32(a, 5) + (b ^ c ^ d) + e + w[i] + 0x6ed9eba1
			a, b, c, d, e = t, a, bits.RotateLeft32(b, 30), c, d
		}
		for i := 40; i < 60; i++ {
			t := bits.RotateLeft32(a, 5) + (b&c | b&d | c&d) + e + w[i] + 0x8f1bbcdc
			a, b, c, d, e = t, a, bits.RotateLeft32(b, 30), c, d
		}
		for i := 60; i < 80; i++ {
			t := bits.RotateLeft32(a, 5) + (b ^ c ^ d) + e + w[i] + 0xca62c1d6
			a, b, c, d, e = t, a, bits.RotateLeft32(b, 30), c, d
		}
		h[0] += a
		h[1] += b
		h[2] += c
		h[3] += d
		h[4] += e
	}
}

// portScrub overwrites the vector registers. The recorder hashes with SHA-256,
// whose round constants would otherwise still be in V16-V31 and hide a missing load.
func portScrub() { sha512.Sum512(nil) }

func TestPort(t *testing.T) {
	golden.SlackAMD64(256) // the AVX2 code loads the next blocks early
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// whole blocks only: the AVX2 code has no length check
		for _, n := range []int{64, 128, 192, 256, 320, 384, 1024, 1280, 4096} {
			for k := 0; k < 4; k++ {
				p := golden.Place[byte](k, n)
				golden.Fill(rng, p)
				var d digest // the fields behind h must keep their garbage
				golden.Fill(rng, d.x[:])
				d.nx, d.len = int(rng.Uint32()), rng.Uint64()
				switch k {
				case 0:
					d.h = portIV
				case 1:
					golden.Fill(rng, d.h[:])
				case 2: // carries out of every word
					for i := range d.h {
						d.h[i] = 1<<32 - 1
					}
				case 3:
					golden.FillEdge(rng, d.h[:])
					for i := range p {
						p[i] = 0xff
					}
				}
				want := d
				refBlock(&want.h, p)
				c := rec.Case(im.Name, fmt.Sprint("blocks", n/64), d.h[:], p)
				portScrub()
				im.Fn(&d, p)
				if d != want {
					t.Fatalf("%s n=%d k=%d: got %+v want %+v", im.Name, n, k, d, want)
				}
				c.Out(d.h[:])
			}
		}
	})
}

// TestPortDigest hashes padded messages and compares with the standard library.
func TestPortDigest(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		for _, n := range []int{0, 1, 3, 55, 56, 63, 64, 65, 119, 120, 1000} {
			msg := make([]byte, n)
			golden.Fill(rng, msg)
			p := append(bytes.Clone(msg), 0x80)
			for len(p)%64 != 56 {
				p = append(p, 0)
			}
			p = binary.BigEndian.AppendUint64(p, uint64(n)*8)
			d := digest{h: portIV}
			im.Fn(&d, p)
			var got []byte
			for _, v := range d.h {
				got = binary.BigEndian.AppendUint32(got, v)
			}
			if want := sha1.Sum(msg); !bytes.Equal(got, want[:]) {
				t.Fatalf("%s n=%d: got %x want %x", im.Name, n, got, want)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{64, 256, 1024, 65536} {
		p, d, label := make([]byte, n), &digest{h: portIV}, fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(d, p)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refBlock(&d.h, p)
			}
		})
		golden.Ref(b, "std", label, n, func(N int) {
			h := sha1.New() // whole blocks go straight to the block function
			for i := 0; i < N; i++ {
				h.Write(p)
			}
		})
	}
}
