//go:build arm64 || plan9_record

package sha256

import (
	"bytes"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(*Digest, []byte)

var portIV = [8]uint32{0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19}

var refK = [64]uint32{
	0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
	0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
	0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
	0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
	0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
	0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
	0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
	0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
}

// refBlock follows the definition in FIPS 180-4, section 6.2.2.
func refBlock(h *[8]uint32, p []byte) {
	var w [64]uint32
	for ; len(p) >= 64; p = p[64:] {
		for i := 0; i < 16; i++ {
			w[i] = binary.BigEndian.Uint32(p[4*i:])
		}
		for i := 16; i < 64; i++ {
			x, y := w[i-2], w[i-15]
			s1 := bits.RotateLeft32(x, -17) ^ bits.RotateLeft32(x, -19) ^ x>>10
			s0 := bits.RotateLeft32(y, -7) ^ bits.RotateLeft32(y, -18) ^ y>>3
			w[i] = s1 + w[i-7] + s0 + w[i-16]
		}
		a, b, c, d, e, f, g, hh := h[0], h[1], h[2], h[3], h[4], h[5], h[6], h[7]
		for i := range w {
			t1 := hh + (bits.RotateLeft32(e, -6) ^ bits.RotateLeft32(e, -11) ^ bits.RotateLeft32(e, -25)) + (e&f ^ ^e&g) + refK[i] + w[i]
			t2 := (bits.RotateLeft32(a, -2) ^ bits.RotateLeft32(a, -13) ^ bits.RotateLeft32(a, -22)) + (a&b ^ a&c ^ b&c)
			hh, g, f, e, d, c, b, a = g, f, e, d+t1, c, b, a, t1+t2
		}
		for i, v := range [8]uint32{a, b, c, d, e, f, g, hh} {
			h[i] += v
		}
	}
}

// portScrub overwrites the vector registers. The recorder hashes with SHA-256,
// whose round constants would otherwise still be in V16-V31 and hide a missing load.
func portScrub() { sha512.Sum512(nil) }

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// whole blocks only: the AVX2 code has no length check
		for _, n := range []int{64, 128, 192, 256, 320, 384, 1024, 1280, 4096} {
			for k := 0; k < 4; k++ {
				p := golden.Place[byte](k, n)
				golden.Fill(rng, p)
				var d Digest // the fields behind h must keep their garbage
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
			d := Digest{h: portIV}
			im.Fn(&d, p)
			var got []byte
			for _, v := range d.h {
				got = binary.BigEndian.AppendUint32(got, v)
			}
			if want := sha256.Sum256(msg); !bytes.Equal(got, want[:]) {
				t.Fatalf("%s n=%d: got %x want %x", im.Name, n, got, want)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{64, 256, 1024, 65536} {
		p, d, label := make([]byte, n), &Digest{h: portIV}, fmt.Sprint("n=", n)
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
			h := sha256.New() // whole blocks go straight to the block function
			for i := 0; i < N; i++ {
				h.Write(p)
			}
		})
	}
}
