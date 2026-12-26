package sm4

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	upstream "plan9asm/crypto/corpus/decryptblockschain/gmsm_sm4/arm64/upstream"
	"plan9asm/crypto/internal/check"
)

type optFn = func(xk *uint32, dst, src []byte, iv *byte)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialDecryptBlocksChain)},
	{Name: "opt", Need: "sm4", Fn: decryptBlocksChain},
}

// GB/T 32907 reference, the S-box computed from its algebraic description.
var sbox = func() (s [256]byte) {
	mul := func(a, b int) (r int) { // GF(2^8) with x^8+x^7+x^6+x^5+x^4+x^2+1
		for ; b > 0; b >>= 1 {
			if b&1 != 0 {
				r ^= a
			}
			if a <<= 1; a > 255 {
				a ^= 0x1f5
			}
		}
		return
	}
	affine := func(x byte) (y byte) {
		for i := 0; i < 8; i++ {
			y |= byte(bits.OnesCount8(x&bits.RotateLeft8(0xa7, i))&1) << i
		}
		return y ^ 0xd3
	}
	inv := make([]int, 256)
	for a := 1; a < 256; a++ {
		for b := 1; b < 256; b++ {
			if mul(a, b) == 1 {
				inv[a] = b
			}
		}
	}
	for i := range s {
		s[i] = affine(byte(inv[affine(byte(i))]))
	}
	return
}()

func refBlock(xk []uint32, dst, src []byte) {
	var x [36]uint32
	for i := 0; i < 4; i++ {
		x[i] = binary.BigEndian.Uint32(src[4*i:])
	}
	for i, k := range xk {
		t := x[i+1] ^ x[i+2] ^ x[i+3] ^ k
		b := uint32(sbox[t>>24])<<24 | uint32(sbox[t>>16&255])<<16 | uint32(sbox[t>>8&255])<<8 | uint32(sbox[t&255])
		x[i+4] = x[i] ^ b ^ bits.RotateLeft32(b, 2) ^ bits.RotateLeft32(b, 10) ^ bits.RotateLeft32(b, 18) ^ bits.RotateLeft32(b, 24)
	}
	for i := 0; i < 4; i++ {
		binary.BigEndian.PutUint32(dst[4*i:], x[35-i])
	}
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for blocks := 1; blocks <= 35; blocks++ {
			for k := 0; k < 4; k++ {
				n := 16 * blocks
				xk, src, iv := check.Place[uint32](k, 32), check.Place[byte](k, n), check.Place[byte](k/2, 16)
				check.Fill(rng, xk)
				check.Fill(rng, src)
				check.Fill(rng, iv)
				if k == 1 {
					src, iv = check.Off[byte](1+blocks%15, n), check.Off[byte](7, 16)
					check.Fill(rng, src)
					check.Fill(rng, iv)
				}
				dst := check.Place[byte](k, n+16*(k&1)) // dst may be longer than src
				if k == 3 {
					dst = src // in place
				}
				rest := bytes.Clone(dst[n:])
				want := make([]byte, n)
				prev := iv
				for i := 0; i < n; i += 16 {
					refBlock(xk, want[i:], src[i:])
					for j := range prev {
						want[i+j] ^= prev[j]
					}
					prev = src[i : i+16]
				}
				last := bytes.Clone(src[n-16:])
				c := rec.Case(im.Name, fmt.Sprint("blocks", blocks), xk, src, iv)
				im.Fn(&xk[0], dst, src, &iv[0])
				if d := check.Diff(dst[:n], want); d != "" || !bytes.Equal(iv, last) || !bytes.Equal(dst[n:], rest) {
					t.Fatalf("%s blocks=%d k=%d: %s iv %x want %x", im.Name, blocks, k, d, iv, last)
				}
				c.Out(dst, iv)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, n := range []int{16, 64, 112, 256, 1024, 65536} {
		xk, src, dst, iv := make([]uint32, 32), make([]byte, n), make([]byte, n), make([]byte, 16)
		rng := check.NewRand(2)
		check.Fill(rng, xk)
		check.Fill(rng, src)
		check.Bench(b, impls, fmt.Sprint("n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&xk[0], dst, src, &iv[0])
			}
		})
	}
}
