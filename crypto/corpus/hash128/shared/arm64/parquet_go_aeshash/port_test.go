//go:build arm64 || plan9_record

package aeshash

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(value [16]byte, seed uintptr) uintptr

var refSbox = func() (s [256]byte) {
	// The multiplicative inverse in GF(2^8), then the affine transformation of FIPS 197.
	for x := range s {
		inv := byte(1)
		for range 254 {
			inv = refGFMul(inv, byte(x))
		}
		s[x] = inv ^ bits.RotateLeft8(inv, 1) ^ bits.RotateLeft8(inv, 2) ^ bits.RotateLeft8(inv, 3) ^ bits.RotateLeft8(inv, 4) ^ 0x63
	}
	return s
}()

func refGFMul(a, b byte) (p byte) {
	for ; b != 0; b >>= 1 {
		if b&1 != 0 {
			p ^= a
		}
		a = a<<1 ^ byte(int8(a)>>7)&0x1b
	}
	return p
}

// refAESENC is one AES round: ShiftRows, SubBytes, MixColumns, AddRoundKey.
func refAESENC(s, key [16]byte) (d [16]byte) {
	for c := range 4 {
		var a [4]byte
		for r := range a {
			a[r] = refSbox[s[(4*(c+r)+r)%16]]
		}
		for r := range a {
			d[4*c+r] = refGFMul(a[r], 2) ^ refGFMul(a[(r+1)%4], 3) ^ a[(r+2)%4] ^ a[(r+3)%4] ^ key[4*c+r]
		}
	}
	return d
}

func refHash(value [16]byte, seed uintptr) uintptr {
	s := [16]byte{8: 16, 10: 16, 12: 16, 14: 16}
	binary.LittleEndian.PutUint64(s[:], uint64(seed))
	for i := range s {
		s[i] ^= aeskeysched[i]
	}
	s = refAESENC(s, s)
	for i := range s {
		s[i] ^= value[i]
	}
	for range 3 {
		s = refAESENC(s, s)
	}
	return uintptr(binary.LittleEndian.Uint64(s[:]))
}

func portValue(rng *rand.Rand, k int) (v [16]byte) {
	switch k % 4 {
	case 0:
		v[k/32%16] = 1 << (k / 4 % 8)
	case 1:
		for i := range k / 4 % 17 {
			v[i] = 0xff
		}
	default:
		golden.Fill(rng, v[:])
	}
	return v
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for k := range 400 {
			if k%8 == 0 {
				golden.Fill(rng, aeskeysched[:])
			}
			value, seed := portValue(rng, k), uintptr(rng.Uint64())
			switch k % 16 {
			case 6:
				seed = 0
			case 7:
				seed = 1 << (k / 16)
			}
			want := refHash(value, seed)
			c := rec.Case(im.Name, fmt.Sprint("g", k/20), value[:], uint64(seed), aeskeysched[:])
			got := im.Fn(value, seed)
			if got != want {
				t.Fatalf("%s %#v, %#x: %#x, want %#x", im.Name, value, seed, got, want)
			}
			c.Out(uint64(got))
		}
	})
}

// TestPortKnown is the known answer of the original's test.
func TestPortKnown(t *testing.T) {
	for i := range aeskeysched {
		aeskeysched[i] = byte(i)
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		if got, ref := im.Fn(portKnownIn, 1), refHash(portKnownIn, 1); got != portKnownOut || ref != portKnownOut {
			t.Fatalf("%s: %#x, reference %#x, want %#x", im.Name, got, ref, uintptr(portKnownOut))
		}
	})
}

var portKnownIn = [16]byte{42}

const portKnownOut = 0x5db3281d2806690a

var portSink uintptr

func BenchmarkPort(b *testing.B) {
	golden.Fill(golden.NewRand(2), aeskeysched[:])
	soft := newPortSoft()
	golden.Bench(b, impls, "independent", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn(portKey(i), uintptr(i))
		}
	})
	golden.Ref(b, "go", "independent", 0, func(N int) {
		for i := 0; i < N; i++ {
			portSink += soft.hash(portKey(i), uintptr(i))
		}
	})
	// Every seed depends on the previous result: latency.
	golden.Bench(b, impls, "chained", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink = fn(portKey(i), portSink)
		}
	})
	golden.Ref(b, "go", "chained", 0, func(N int) {
		for i := 0; i < N; i++ {
			portSink = soft.hash(portKey(i), portSink)
		}
	})
}

// portKey takes the keys from memory; a key that has just been written there would
// stall the copy that passes it.
func portKey(i int) [16]byte { return portKeys[i&255] }

var portKeys = func() (k [256][16]byte) {
	for i := range k {
		golden.Fill(golden.NewRand(uint64(i)), k[i][:])
	}
	return k
}()

// portSoft is AES with the usual tables of 32-bit words, the fastest portable form.
type portSoft [4][256]uint32

func newPortSoft() *portSoft {
	t := new(portSoft)
	for x, s := range refSbox {
		w := uint32(refGFMul(s, 2)) | uint32(s)<<8 | uint32(s)<<16 | uint32(refGFMul(s, 3))<<24
		for i := range t {
			t[i][x] = bits.RotateLeft32(w, 8*i)
		}
	}
	return t
}

// round is AESENC(a, k), with the state in two 64-bit words.
func (t *portSoft) round(a, b, ka, kb uint64) (uint64, uint64) {
	c0 := t[0][byte(a)] ^ t[1][byte(a>>40)] ^ t[2][byte(b>>16)] ^ t[3][byte(b>>56)]
	c1 := t[0][byte(a>>32)] ^ t[1][byte(b>>8)] ^ t[2][byte(b>>48)] ^ t[3][byte(a>>24)]
	c2 := t[0][byte(b)] ^ t[1][byte(b>>40)] ^ t[2][byte(a>>16)] ^ t[3][byte(a>>56)]
	c3 := t[0][byte(b>>32)] ^ t[1][byte(a>>8)] ^ t[2][byte(a>>48)] ^ t[3][byte(b>>24)]
	return uint64(c0) | uint64(c1)<<32 ^ ka, uint64(c2) | uint64(c3)<<32 ^ kb
}

func (t *portSoft) hash(value [16]byte, seed uintptr) uintptr {
	le := binary.LittleEndian
	a, b := uint64(seed)^le.Uint64(aeskeysched[0:]), 0x0010001000100010^le.Uint64(aeskeysched[8:])
	a, b = t.round(a, b, a, b)
	a, b = a^le.Uint64(value[0:]), b^le.Uint64(value[8:])
	a, b = t.round(a, b, a, b)
	a, b = t.round(a, b, a, b)
	a, _ = t.round(a, b, a, b)
	return uintptr(a)
}

func TestPortSoft(t *testing.T) {
	rng := golden.NewRand(4)
	golden.Fill(rng, aeskeysched[:])
	soft := newPortSoft()
	for k := range 50 {
		v, seed := portValue(rng, k), uintptr(rng.Uint64())
		if got, want := soft.hash(v, seed), refHash(v, seed); got != want {
			t.Fatalf("table version %#x, want %#x", got, want)
		}
	}
}
