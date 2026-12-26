//go:build arm64 || plan9_record

// Origin: goQuarter and goHChaCha from golang/crypto, chacha20/chacha_generic.go (BSD-3-Clause).

package hardware

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(key, nonce []byte, dst *byte)

// refBlock is the ChaCha20 permutation of RFC 8439, section 2.3.
func refBlock(x *[16]uint32) {
	qr := func(a, b, c, d int) {
		x[a] += x[b]
		x[d] = bits.RotateLeft32(x[d]^x[a], 16)
		x[c] += x[d]
		x[b] = bits.RotateLeft32(x[b]^x[c], 12)
		x[a] += x[b]
		x[d] = bits.RotateLeft32(x[d]^x[a], 8)
		x[c] += x[d]
		x[b] = bits.RotateLeft32(x[b]^x[c], 7)
	}
	for i := 0; i < 10; i++ {
		for k := 0; k < 4; k++ {
			qr(k, 4+k, 8+k, 12+k)
		}
		for k := 0; k < 4; k++ {
			qr(k, 4+(k+1)%4, 8+(k+2)%4, 12+(k+3)%4)
		}
	}
}

// refHChaCha follows draft-irtf-cfrg-xchacha, section 2.2.
func refHChaCha(key, nonce []byte) (out [32]byte) {
	x := [16]uint32{0x61707865, 0x3320646e, 0x79622d32, 0x6b206574}
	for i := 0; i < 8; i++ {
		x[4+i] = binary.LittleEndian.Uint32(key[4*i:])
	}
	for i := 0; i < 4; i++ {
		x[12+i] = binary.LittleEndian.Uint32(nonce[4*i:])
	}
	refBlock(&x)
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint32(out[4*i:], x[i])
		binary.LittleEndian.PutUint32(out[16+4*i:], x[12+i])
	}
	return out
}

func goQuarter(a, b, c, d uint32) (uint32, uint32, uint32, uint32) {
	a += b
	d = bits.RotateLeft32(d^a, 16)
	c += d
	b = bits.RotateLeft32(b^c, 12)
	a += b
	d = bits.RotateLeft32(d^a, 8)
	c += d
	b = bits.RotateLeft32(b^c, 7)
	return a, b, c, d
}

// goHChaCha keeps the state in local variables, like golang.org/x/crypto.
func goHChaCha(key *[32]byte, nonce *[16]byte, dst *[32]byte) {
	le := binary.LittleEndian
	x0, x1, x2, x3 := uint32(0x61707865), uint32(0x3320646e), uint32(0x79622d32), uint32(0x6b206574)
	x4, x5, x6, x7 := le.Uint32(key[0:]), le.Uint32(key[4:]), le.Uint32(key[8:]), le.Uint32(key[12:])
	x8, x9, x10, x11 := le.Uint32(key[16:]), le.Uint32(key[20:]), le.Uint32(key[24:]), le.Uint32(key[28:])
	x12, x13, x14, x15 := le.Uint32(nonce[0:]), le.Uint32(nonce[4:]), le.Uint32(nonce[8:]), le.Uint32(nonce[12:])
	for i := 0; i < 10; i++ {
		x0, x4, x8, x12 = goQuarter(x0, x4, x8, x12)
		x1, x5, x9, x13 = goQuarter(x1, x5, x9, x13)
		x2, x6, x10, x14 = goQuarter(x2, x6, x10, x14)
		x3, x7, x11, x15 = goQuarter(x3, x7, x11, x15)
		x0, x5, x10, x15 = goQuarter(x0, x5, x10, x15)
		x1, x6, x11, x12 = goQuarter(x1, x6, x11, x12)
		x2, x7, x8, x13 = goQuarter(x2, x7, x8, x13)
		x3, x4, x9, x14 = goQuarter(x3, x4, x9, x14)
	}
	le.PutUint32(dst[0:], x0)
	le.PutUint32(dst[4:], x1)
	le.PutUint32(dst[8:], x2)
	le.PutUint32(dst[12:], x3)
	le.PutUint32(dst[16:], x12)
	le.PutUint32(dst[20:], x13)
	le.PutUint32(dst[24:], x14)
	le.PutUint32(dst[28:], x15)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for k := 0; k < 160; k++ {
			key, nonce, dst := golden.Place[byte](k, 32), golden.Place[byte](k/2, 16), golden.Place[byte](k+1, 32)
			switch k / 4 % 4 {
			case 1: // unaligned
				key, nonce, dst = golden.Off[byte](1+k%16, 32), golden.Off[byte](3+k%13, 16), golden.Off[byte](7+k%9, 32)
			case 2: // dst overlaps the inputs
				dst = golden.Off[byte](k%16, 48)
				key, nonce, dst = dst[:32], dst[32:], dst[k%16:][:32]
			}
			golden.Fill(rng, key)
			golden.Fill(rng, nonce)
			if k%4 == 3 {
				for i := range nonce {
					nonce[i] = 0xff
				}
			}
			want := refHChaCha(key, nonce)
			p := &dst[0]
			c := rec.Case(im.Name, fmt.Sprint("k", k/8), key, nonce)
			im.Fn(key, nonce, p)
			if !bytes.Equal(dst, want[:]) {
				t.Fatalf("%s k=%d: got %x want %x", im.Name, k, dst, want)
			}
			c.Out(dst)
		}
	})
}

// TestPortVector uses the example of draft-irtf-cfrg-xchacha, section 2.2.1.
func TestPortVector(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		key := make([]byte, 32)
		for i := range key {
			key[i] = byte(i)
		}
		nonce, _ := hex.DecodeString("000000090000004a0000000031415927")
		var dst, dst2 [32]byte
		im.Fn(key, nonce, &dst[0])
		goHChaCha((*[32]byte)(key), (*[16]byte)(nonce), &dst2)
		const want = "82413b4227b27bfed30e42508a877d73a0f9e4d58a74a853c12ec41326d3ecdc"
		if got, got2 := hex.EncodeToString(dst[:]), hex.EncodeToString(dst2[:]); got != want || got2 != want {
			t.Fatalf("%s: got %s, Go version %s, want %s", im.Name, got, got2, want)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	var key [32]byte
	var nonce [16]byte
	golden.Bench(b, impls, "chain", 32, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(key[:], nonce[:], &key[0])
		}
	})
	golden.Ref(b, "go", "chain", 32, func(N int) {
		for i := 0; i < N; i++ {
			goHChaCha(&key, &nonce, &key)
		}
	})
}
