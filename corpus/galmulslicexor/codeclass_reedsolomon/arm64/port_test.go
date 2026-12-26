//go:build arm64 || plan9_record

package reedsolomon

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(low, high, in, out []byte)

// refMul multiplies in GF(2^8) with the polynomial 0x11d.
func refMul(a, b byte) (p byte) {
	for ; b != 0; b >>= 1 {
		if b&1 != 0 {
			p ^= a
		}
		carry := a >> 7
		a = a<<1 ^ carry*0x1d
	}
	return p
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	rec16 := golden.Open(t, "floor16")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(290, 511, 512, 1000, 1024, 4096) {
			for k := 0; k < 6; k++ {
				low, high := golden.Place[byte](k, 16), golden.Place[byte](k/2, 16)
				golden.Fill(rng, low) // the tables may hold anything
				golden.Fill(rng, high)
				coeff := byte(rng.Uint32())
				if k&1 == 1 {
					for i := range low {
						low[i], high[i] = refMul(coeff, byte(i)), refMul(coeff, byte(i<<4))
					}
				}
				in, out := golden.Place[byte](k, n), golden.Place[byte](k+k/2, n+k)
				off := rng.IntN(64)
				switch k {
				case 2:
					in, out = golden.Off[byte](off, n), golden.Off[byte](off/2*2+1, n)
				case 3: // both aligned to 16 bytes, a separate loop of the SSSE3 version
					in, out = golden.Off[byte](off&^15, n), golden.Off[byte](0, n)
				}
				golden.Fill(rng, in)
				golden.Fill(rng, out)
				if k == 5 {
					out = in
				}
				// The AVX2 version stops at a multiple of 32, SSSE3 and the port at 16.
				done, r := n&^15, rec
				if n&16 != 0 {
					if r = rec16; im.Need == "avx2" {
						done = n &^ 31
					}
				}
				want := append([]byte(nil), out...)
				for i, v := range in[:done] {
					if k&1 == 1 {
						want[i] ^= refMul(coeff, v)
					} else {
						want[i] ^= low[v&15] ^ high[v>>4]
					}
				}
				if r == rec16 && im.Need == "avx2" {
					im.Fn(low, high, in, out)
				} else {
					c := r.Case(im.Name, fmt.Sprint("n", n/8), low, high, in, out)
					im.Fn(low, high, in, out)
					c.Out(out)
				}
				if d := golden.Diff(out, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	var low, high [16]byte
	var table [256]byte // the plain Go version of the upstream package looks up whole bytes
	for i := range table {
		table[i] = refMul(200, byte(i))
	}
	for i := range low {
		low[i], high[i] = table[i], table[i<<4]
	}
	for _, n := range []int{16, 48, 240, 1024, 65536} {
		label, in, out := fmt.Sprint("n=", n), golden.Off[byte](0, n), golden.Off[byte](0, n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(low[:], high[:], in, out)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				out := out[:len(in)]
				for j, v := range in {
					out[j] ^= table[v]
				}
			}
		})
	}
}
