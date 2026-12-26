//go:build arm64 || plan9_record

package aes

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"
	"unsafe"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(dst, src *uint64, rkeys *uint64)

const portRounds = 1

// refSbox is SubBytes of FIPS 197, section 5.1.1: the inverse in GF(2^8), then
// an affine transformation.
var refSbox = func() (s [256]byte) {
	for i := range s {
		var inv byte
		for j := 1; j < 256; j++ {
			if refMul(byte(i), byte(j)) == 1 {
				inv = byte(j)
			}
		}
		r := bits.RotateLeft8
		s[i] = inv ^ r(inv, 1) ^ r(inv, 2) ^ r(inv, 3) ^ r(inv, 4) ^ 0x63
	}
	return s
}()

// refMul multiplies in GF(2^8) modulo x^8+x^4+x^3+x+1.
func refMul(a, b byte) (p byte) {
	for ; b != 0; b >>= 1 {
		if b&1 != 0 {
			p ^= a
		}
		a = a<<1 ^ a>>7*0x1b
	}
	return p
}

// refSub is SubBytes and ShiftRows.
func refSub(s [16]byte) (o [16]byte) {
	for i := range o {
		o[i] = refSbox[s[(i+4*(i%4))%16]]
	}
	return o
}

// refRound is one full encryption round.
func refRound(s, key [16]byte) (o [16]byte) {
	s = refSub(s)
	for i := range o {
		c, r := i&^3, i%4
		o[i] = refMul(s[i], 2) ^ refMul(s[c+(r+1)%4], 3) ^ s[c+(r+2)%4] ^ s[c+(r+3)%4] ^ key[i]
	}
	return o
}

// goTable holds SubBytes and MixColumns of one byte, for a fast Go version.
var goTable = func() (t [4][256]uint32) {
	for i, s := range refSbox {
		w := uint32(refMul(s, 2)) | uint32(s)<<8 | uint32(s)<<16 | uint32(refMul(s, 3))<<24
		for k := range t {
			t[k][i] = bits.RotateLeft32(w, 8*k)
		}
	}
	return t
}()

func goRound(a, b, c, d uint32, k *[4]uint32) (uint32, uint32, uint32, uint32) {
	t := &goTable
	return t[0][uint8(a)] ^ t[1][uint8(b>>8)] ^ t[2][uint8(c>>16)] ^ t[3][d>>24] ^ k[0],
		t[0][uint8(b)] ^ t[1][uint8(c>>8)] ^ t[2][uint8(d>>16)] ^ t[3][a>>24] ^ k[1],
		t[0][uint8(c)] ^ t[1][uint8(d>>8)] ^ t[2][uint8(a>>16)] ^ t[3][b>>24] ^ k[2],
		t[0][uint8(d)] ^ t[1][uint8(a>>8)] ^ t[2][uint8(b>>16)] ^ t[3][c>>24] ^ k[3]
}

func refBytes(v []uint64) (b [16]byte) {
	binary.LittleEndian.PutUint64(b[:], v[0])
	binary.LittleEndian.PutUint64(b[8:], v[1])
	return b
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for k := 0; k < 120; k++ {
			// The original needs 16-byte alignment, which both placements have.
			dst, src, keys := golden.Place[uint64](k, 2), golden.Place[uint64](k+1, 2), golden.Place[uint64](k/2, 2*portRounds)
			golden.Fill(rng, src)
			golden.Fill(rng, keys)
			switch k % 5 {
			case 1: // every S-box entry
				for i := range src {
					src[i] = uint64(k)*0x0101010101010101 + uint64(i)*0x0808080808080808 + 0x0706050403020100
				}
			case 2:
				clear(keys)
			case 3:
				golden.FillEdge(rng, src)
				golden.FillEdge(rng, keys)
			case 4: // in place, or over the round key
				dst = src
				if k%2 == 0 {
					dst = keys
				}
			}
			s := refBytes(src)
			for r := 0; r < portRounds; r++ {
				s = refRound(s, refBytes(keys[2*r:]))
			}
			d, p := &dst[0], &src[0]
			q := &keys[0]
			c := rec.Case(im.Name, fmt.Sprint("k", k/6), src, keys)
			im.Fn(d, p, q)
			if got := refBytes(dst); got != s {
				t.Fatalf("%s k=%d: got %x want %x", im.Name, k, got, s)
			}
			c.Out(dst)
		}
	})
}

// TestPortAES compares with a round of the example in FIPS 197, appendix B.
func TestPortAES(t *testing.T) {
	src := [16]byte{0x19, 0x3d, 0xe3, 0xbe, 0xa0, 0xf4, 0xe2, 0x2b, 0x9a, 0xc6, 0x8d, 0x2a, 0xe9, 0xf8, 0x48, 0x08}
	key := [16]byte{0xa0, 0xfa, 0xfe, 0x17, 0x88, 0x54, 0x2c, 0xb1, 0x23, 0xa3, 0x39, 0x39, 0x2a, 0x6c, 0x76, 0x05}
	want := [16]byte{0xa4, 0x9c, 0x7f, 0xf2, 0x68, 0x9f, 0x35, 0x2b, 0x6b, 0x5b, 0xea, 0x43, 0x02, 0x6a, 0x50, 0x49}
	if got := refRound(src, key); got != want {
		t.Fatalf("reference: got %x want %x", got, want)
	}
}

func BenchmarkPort(b *testing.B) {
	s, keys := golden.New[[2]uint64](0), golden.New[[2 * portRounds]uint64](0)
	golden.Fill(golden.NewRand(1), keys[:])
	q := &keys[0]
	golden.Bench(b, impls, "chain", 16, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&s[0], &s[0], q)
		}
	})
	golden.Ref(b, "go", "chain", 16, func(N int) {
		ks := (*[portRounds][4]uint32)(unsafe.Pointer(keys))
		for i := 0; i < N; i++ {
			a, b, c, d := uint32(s[0]), uint32(s[0]>>32), uint32(s[1]), uint32(s[1]>>32)
			for r := range ks {
				a, b, c, d = goRound(a, b, c, d, &ks[r])
			}
			s[0], s[1] = uint64(a)|uint64(b)<<32, uint64(c)|uint64(d)<<32
		}
	})
}
