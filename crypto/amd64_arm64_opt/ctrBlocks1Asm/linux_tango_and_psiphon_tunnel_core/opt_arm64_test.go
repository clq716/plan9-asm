package aes

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"
	"unsafe"

	upstream "plan9asm/amd64_arm64_opt/ctrBlocks1Asm/linux_tango_and_psiphon_tunnel_core/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

const blocks = 1

type optFn = func(nr int, xk *[60]uint32, dst, src *[blocks * BlockSize]byte, ivlo, ivhi uint64)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialCtrBlocks1Asm)},
	{Name: "opt", Need: "aes", Fn: ctrBlocks1Asm},
}

// sbox by exponentiation in GF(2^8)
var sbox = func() (s [256]byte) {
	p, q := byte(1), byte(1)
	for {
		p ^= p<<1 ^ p>>7*0x1b // times 3
		q ^= q << 1           // divided by 3
		q ^= q << 2
		q ^= q << 4
		q ^= q >> 7 * 9
		s[p] = q ^ bits.RotateLeft8(q, 1) ^ bits.RotateLeft8(q, 2) ^ bits.RotateLeft8(q, 3) ^ bits.RotateLeft8(q, 4) ^ 0x63
		if p == 1 {
			s[0] = 0x63
			return
		}
	}
}()

// expand writes the key schedule of FIPS 197 in memory order.
func expand(xk *[60]uint32, key []byte) (nr int) {
	n := len(key) / 4
	nr = n + 6
	sub := func(w uint32) uint32 {
		return uint32(sbox[w&255]) | uint32(sbox[w>>8&255])<<8 | uint32(sbox[w>>16&255])<<16 | uint32(sbox[w>>24])<<24
	}
	rcon := uint32(1)
	for i := 0; i < 4*(nr+1); i++ {
		if i < n {
			xk[i] = binary.LittleEndian.Uint32(key[4*i:])
			continue
		}
		t := xk[i-1]
		if i%n == 0 {
			t = sub(bits.RotateLeft32(t, -8)) ^ rcon
			rcon = rcon<<1 ^ rcon>>7*0x11b
		} else if n == 8 && i%8 == 4 {
			t = sub(t)
		}
		xk[i] = xk[i-n] ^ t
	}
	return
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, size := range []int{16, 24, 32} {
			for k := 0; k < 60; k++ {
				key := make([]byte, size)
				check.Fill(rng, key)
				xk := check.New[[60]uint32](k)
				nr := expand(xk, key)
				src := check.New[[blocks * BlockSize]byte](k / 2)
				check.Fill(rng, src[:])
				dst := check.New[[blocks * BlockSize]byte](k)
				var lo, hi uint64 // the carry leaves the low half after each block, and never
				switch k % 3 {
				case 0:
					lo, hi = rng.Uint64(), rng.Uint64()
				case 1:
					lo, hi = -uint64(k%(blocks+2)), rng.Uint64()
				case 2:
					lo, hi = -uint64(k%(blocks+2)), ^uint64(0)-uint64(k&1)
				}
				switch k % 5 { // overlapping buffers: src is read before dst is written
				case 1:
					dst = src
				case 2:
					b := check.Off[byte](k%16, (blocks+1)*BlockSize)
					check.Fill(rng, b)
					src, dst = (*[blocks * BlockSize]byte)(b), (*[blocks * BlockSize]byte)(b[1+k%16:])
				case 3:
					b := check.Off[byte](k%16, (blocks+1)*BlockSize)
					check.Fill(rng, b)
					dst, src = (*[blocks * BlockSize]byte)(b), (*[blocks * BlockSize]byte)(b[1+k%16:])
				}
				block, _ := aes.NewCipher(key)
				iv := binary.BigEndian.AppendUint64(binary.BigEndian.AppendUint64(nil, hi), lo)
				want := make([]byte, len(src))
				cipher.NewCTR(block, iv).XORKeyStream(want, src[:])
				c := rec.Case(im.Name, fmt.Sprint("key", size), xk, src, lo, hi)
				im.Fn(nr, xk, dst, src, lo, hi)
				if d := check.Diff(dst[:], want); d != "" {
					t.Fatalf("%s key size %d k=%d: %s", im.Name, size, k, d)
				}
				c.Out(dst)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	// as in crypto/aes, where the key schedule follows an 8-byte field
	xk := (*[60]uint32)(unsafe.Pointer(&check.Off[uint32](8, 60)[0]))
	var src, dst [blocks * BlockSize]byte
	for _, size := range []int{16, 24, 32} {
		nr := expand(xk, make([]byte, size))
		check.Bench(b, impls, fmt.Sprint("aes", 8*size), blocks*BlockSize, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(nr, xk, &dst, &src, uint64(i)*blocks, 1)
			}
		})
	}
}
