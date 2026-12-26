//go:build arm64 || plan9_record

package aes

import (
	"crypto/aes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(dst, src *[16]byte, ks []uint32)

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

// refExpand is the key expansion of FIPS 197, section 5.2, with the four bytes of
// a word in memory order.
func refExpand(key []byte) []uint32 {
	n := len(key) / 4
	w := make([]uint32, 4*(n+7))
	sub := func(x uint32) uint32 {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], x)
		for i := range b {
			b[i] = refSbox[b[i]]
		}
		return binary.LittleEndian.Uint32(b[:])
	}
	rcon := byte(1)
	for i := range w {
		if i < n {
			w[i] = binary.LittleEndian.Uint32(key[4*i:])
			continue
		}
		x := w[i-1]
		if i%n == 0 {
			x = sub(bits.RotateLeft32(x, -8)) ^ uint32(rcon)
			rcon = refMul(rcon, 2)
		} else if n == 8 && i%n == 4 {
			x = sub(x)
		}
		w[i] = w[i-n] ^ x
	}
	return w
}

// refEncrypt is the cipher of FIPS 197, section 5.1.
func refEncrypt(s [16]byte, ks []uint32) [16]byte {
	key := func(r int) (k [16]byte) {
		for i := range k {
			k[i] = byte(ks[4*r+i/4] >> (8 * (i % 4)))
		}
		return k
	}
	xor := func(a, b [16]byte) [16]byte {
		for i := range a {
			a[i] ^= b[i]
		}
		return a
	}
	last := len(ks)/4 - 1
	s = xor(s, key(0))
	for r := 1; r < last; r++ {
		s = refRound(s, key(r))
	}
	return xor(refSub(s), key(last))
}

func goEncrypt(dst, src *[16]byte, ks []uint32) {
	le := binary.LittleEndian
	a, b, c, d := le.Uint32(src[0:])^ks[0], le.Uint32(src[4:])^ks[1], le.Uint32(src[8:])^ks[2], le.Uint32(src[12:])^ks[3]
	ks = ks[4:]
	for ; len(ks) >= 8; ks = ks[4:] {
		a, b, c, d = goRound(a, b, c, d, (*[4]uint32)(ks))
	}
	s := &refSbox
	f := func(a, b, c, d uint32) uint32 {
		return uint32(s[uint8(a)]) | uint32(s[uint8(b>>8)])<<8 | uint32(s[uint8(c>>16)])<<16 | uint32(s[d>>24])<<24
	}
	le.PutUint32(dst[0:], f(a, b, c, d)^ks[0])
	le.PutUint32(dst[4:], f(b, c, d, a)^ks[1])
	le.PutUint32(dst[8:], f(c, d, a, b)^ks[2])
	le.PutUint32(dst[12:], f(d, a, b, c)^ks[3])
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for k := 0; k < 120; k++ {
			n := []int{16, 24, 32}[k%3]
			dst, src := golden.New[[16]byte](k), golden.New[[16]byte](k+1)
			golden.Fill(rng, src[:])
			ks := golden.Place[uint32](k/2, n+28)
			switch k / 3 % 4 {
			case 0: // no relation between the round keys
				golden.Fill(rng, ks)
			case 1:
				golden.FillEdge(rng, ks)
			default:
				key := make([]byte, n)
				golden.Fill(rng, key)
				copy(ks, refExpand(key))
				want, got := make([]byte, 16), refEncrypt(*src, ks)
				block, _ := aes.NewCipher(key)
				if block.Encrypt(want, src[:]); string(got[:]) != string(want) {
					t.Fatalf("reference: got %x, crypto/aes %x", got, want)
				}
			}
			if k/3%4 == 3 {
				dst = src
			}
			want := refEncrypt(*src, ks)
			c := rec.Case(im.Name, fmt.Sprintf("aes%d-%d", 8*n, k/24), src, ks)
			im.Fn(dst, src, ks)
			if *dst != want {
				t.Fatalf("%s k=%d: got %x want %x", im.Name, k, *dst, want)
			}
			c.Out(dst)
		}
	})
}

// TestPortVectors uses the examples in FIPS 197, appendix C.
func TestPortVectors(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for i, want := range []string{"69c4e0d86a7b0430d8cdb78070b4c55a", "dda97ca4864cdfe06eaf70a0ec0d7191", "8ea2b7ca516745bfeafc49904b496089"} {
			var src, dst [16]byte
			key := make([]byte, 16+8*i)
			for j := range key {
				key[j] = byte(j)
			}
			for j := range src {
				src[j] = byte(j * 0x11)
			}
			im.Fn(&dst, &src, refExpand(key))
			if got := hex.EncodeToString(dst[:]); got != want {
				t.Fatalf("%s AES-%d: got %s want %s", im.Name, 8*len(key), got, want)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{16, 32} {
		key, s := make([]byte, n), new([16]byte)
		ks, label := refExpand(key), fmt.Sprintf("AES-%d", 8*n)
		golden.Bench(b, impls, label, 16, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(s, s, ks)
			}
		})
		golden.Ref(b, "go", label, 16, func(N int) {
			for i := 0; i < N; i++ {
				goEncrypt(s, s, ks)
			}
		})
		block, _ := aes.NewCipher(key)
		golden.Ref(b, "std", label, 16, func(N int) {
			for i := 0; i < N; i++ {
				block.Encrypt(s[:], s[:])
			}
		})
	}
}
