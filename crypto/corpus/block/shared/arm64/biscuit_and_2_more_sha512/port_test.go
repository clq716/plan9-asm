//go:build arm64 || plan9_record

package sha512

import (
	"bytes"
	"crypto/sha512"
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(*digest, []byte)

var portIV = [8]uint64{
	0x6a09e667f3bcc908, 0xbb67ae8584caa73b, 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1,
	0x510e527fade682d1, 0x9b05688c2b3e6c1f, 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179,
}

var refK = [80]uint64{
	0x428a2f98d728ae22, 0x7137449123ef65cd, 0xb5c0fbcfec4d3b2f, 0xe9b5dba58189dbbc,
	0x3956c25bf348b538, 0x59f111f1b605d019, 0x923f82a4af194f9b, 0xab1c5ed5da6d8118,
	0xd807aa98a3030242, 0x12835b0145706fbe, 0x243185be4ee4b28c, 0x550c7dc3d5ffb4e2,
	0x72be5d74f27b896f, 0x80deb1fe3b1696b1, 0x9bdc06a725c71235, 0xc19bf174cf692694,
	0xe49b69c19ef14ad2, 0xefbe4786384f25e3, 0x0fc19dc68b8cd5b5, 0x240ca1cc77ac9c65,
	0x2de92c6f592b0275, 0x4a7484aa6ea6e483, 0x5cb0a9dcbd41fbd4, 0x76f988da831153b5,
	0x983e5152ee66dfab, 0xa831c66d2db43210, 0xb00327c898fb213f, 0xbf597fc7beef0ee4,
	0xc6e00bf33da88fc2, 0xd5a79147930aa725, 0x06ca6351e003826f, 0x142929670a0e6e70,
	0x27b70a8546d22ffc, 0x2e1b21385c26c926, 0x4d2c6dfc5ac42aed, 0x53380d139d95b3df,
	0x650a73548baf63de, 0x766a0abb3c77b2a8, 0x81c2c92e47edaee6, 0x92722c851482353b,
	0xa2bfe8a14cf10364, 0xa81a664bbc423001, 0xc24b8b70d0f89791, 0xc76c51a30654be30,
	0xd192e819d6ef5218, 0xd69906245565a910, 0xf40e35855771202a, 0x106aa07032bbd1b8,
	0x19a4c116b8d2d0c8, 0x1e376c085141ab53, 0x2748774cdf8eeb99, 0x34b0bcb5e19b48a8,
	0x391c0cb3c5c95a63, 0x4ed8aa4ae3418acb, 0x5b9cca4f7763e373, 0x682e6ff3d6b2b8a3,
	0x748f82ee5defb2fc, 0x78a5636f43172f60, 0x84c87814a1f0ab72, 0x8cc702081a6439ec,
	0x90befffa23631e28, 0xa4506cebde82bde9, 0xbef9a3f7b2c67915, 0xc67178f2e372532b,
	0xca273eceea26619c, 0xd186b8c721c0c207, 0xeada7dd6cde0eb1e, 0xf57d4f7fee6ed178,
	0x06f067aa72176fba, 0x0a637dc5a2c898a6, 0x113f9804bef90dae, 0x1b710b35131c471b,
	0x28db77f523047d84, 0x32caab7b40c72493, 0x3c9ebe0a15c9bebc, 0x431d67c49c100d4c,
	0x4cc5d4becb3e42b6, 0x597f299cfc657e2a, 0x5fcb6fab3ad6faec, 0x6c44198c4a475817,
}

// refBlock follows the definition in FIPS 180-4, section 6.4.2.
func refBlock(h *[8]uint64, p []byte) {
	var w [80]uint64
	for ; len(p) >= 128; p = p[128:] {
		for i := 0; i < 16; i++ {
			w[i] = binary.BigEndian.Uint64(p[8*i:])
		}
		for i := 16; i < 80; i++ {
			x, y := w[i-2], w[i-15]
			s1 := bits.RotateLeft64(x, -19) ^ bits.RotateLeft64(x, -61) ^ x>>6
			s0 := bits.RotateLeft64(y, -1) ^ bits.RotateLeft64(y, -8) ^ y>>7
			w[i] = s1 + w[i-7] + s0 + w[i-16]
		}
		a, b, c, d, e, f, g, hh := h[0], h[1], h[2], h[3], h[4], h[5], h[6], h[7]
		for i := range w {
			t1 := hh + (bits.RotateLeft64(e, -14) ^ bits.RotateLeft64(e, -18) ^ bits.RotateLeft64(e, -41)) + (e&f ^ ^e&g) + refK[i] + w[i]
			t2 := (bits.RotateLeft64(a, -28) ^ bits.RotateLeft64(a, -34) ^ bits.RotateLeft64(a, -39)) + (a&b ^ a&c ^ b&c)
			hh, g, f, e, d, c, b, a = g, f, e, d+t1, c, b, a, t1+t2
		}
		for i, v := range [8]uint64{a, b, c, d, e, f, g, hh} {
			h[i] += v
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(260, 383, 384, 385, 639, 640, 1000, 4096+127) {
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
						d.h[i] = 1<<64 - 1
					}
				case 3:
					golden.FillEdge(rng, d.h[:])
					for i := range p {
						p[i] = 0xff
					}
				}
				want := d
				refBlock(&want.h, p)
				c := rec.Case(im.Name, fmt.Sprint("blocks", n/128), d.h[:], p)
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
		for _, n := range []int{0, 1, 3, 111, 112, 127, 128, 129, 239, 240, 1000} {
			msg := make([]byte, n)
			golden.Fill(rng, msg)
			p := append(bytes.Clone(msg), 0x80)
			for len(p)%128 != 112 {
				p = append(p, 0)
			}
			p = binary.BigEndian.AppendUint64(append(p, make([]byte, 8)...), uint64(n)*8)
			d := digest{h: portIV}
			im.Fn(&d, p)
			var got []byte
			for _, v := range d.h {
				got = binary.BigEndian.AppendUint64(got, v)
			}
			if want := sha512.Sum512(msg); !bytes.Equal(got, want[:]) {
				t.Fatalf("%s n=%d: got %x want %x", im.Name, n, got, want)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{128, 256, 1024, 65536} {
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
			h := sha512.New() // whole blocks go straight to the block function
			for i := 0; i < N; i++ {
				h.Write(p)
			}
		})
	}
}
