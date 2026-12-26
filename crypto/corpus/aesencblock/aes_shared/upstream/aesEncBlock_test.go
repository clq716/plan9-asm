package aes

import (
	"bytes"
	"crypto/aes"
	"encoding/binary"
	"testing"
)

// buildSBox derives the AES S-box from GF(2^8) inversion (generator 3)
// plus the affine transform. Anchors: sbox[0]=0x63, sbox[1]=0x7c (FIPS-197).
func buildSBox() [256]byte {
	var logT, expT [256]byte
	x := byte(1)
	for i := 0; i < 255; i++ {
		expT[i] = x
		logT[x] = byte(i)
		xt := x
		hi := xt >> 7
		xt <<= 1
		if hi == 1 {
			xt ^= 0x1b
		}
		x = xt ^ x
	}
	var s [256]byte
	for i := 0; i < 256; i++ {
		var inv byte
		if i != 0 {
			inv = expT[255-int(logT[byte(i)])%255]
		}
		res := byte(0)
		for bit := 0; bit < 8; bit++ {
			v := ((inv >> uint(bit)) & 1) ^ ((inv >> uint((bit+4)%8)) & 1) ^
				((inv >> uint((bit+5)%8)) & 1) ^ ((inv >> uint((bit+6)%8)) & 1) ^
				((inv >> uint((bit+7)%8)) & 1) ^ ((0x63 >> uint(bit)) & 1)
			res |= v << uint(bit)
		}
		s[i] = res
	}
	return s
}

// expandKey128 implements the FIPS-197 AES-128 key expansion (44 words).
// Words are little-endian, matching how the asm loads ks via MOVOU.
func expandKey128(key []byte) []uint32 {
	sb := buildSBox()
	rcon := []byte{0x01, 0x02, 0x04, 0x08, 0x10, 0x20, 0x40, 0x80, 0x1b, 0x36}
	w := make([]byte, 176)
	copy(w[0:16], key)
	for i := 16; i < 176; i += 4 {
		t := append([]byte(nil), w[i-4:i]...)
		if i%16 == 0 {
			t = []byte{sb[t[1]], sb[t[2]], sb[t[3]], sb[t[0]]}
			t[0] ^= rcon[i/16-1]
		}
		for j := 0; j < 4; j++ {
			w[i+j] = w[i-16+j] ^ t[j]
		}
	}
	ks := make([]uint32, 44)
	for i := range ks {
		ks[i] = binary.LittleEndian.Uint32(w[4*i:])
	}
	return ks
}

// TestAesEncBlockFIPS197: FIPS-197 Appendix C.1 vector
// key 000102...0f, plaintext 00112233..., ciphertext 69c4e0d8...
func TestAesEncBlockFIPS197(t *testing.T) {
	key := []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07,
		0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f}
	pt := []byte{0x00, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77,
		0x88, 0x99, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	want := []byte{0x69, 0xc4, 0xe0, 0xd8, 0x6a, 0x7b, 0x04, 0x30,
		0xd8, 0xcd, 0xb7, 0x80, 0x70, 0xb4, 0xc5, 0x5a}
	ks := expandKey128(key)
	var dst [16]byte
	aesEncBlock(&dst, (*[16]byte)(pt), ks)
	if !bytes.Equal(dst[:], want) {
		t.Fatalf("aesEncBlock = %x, want %x", dst[:], want)
	}
	c, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	var want2 [16]byte
	c.Encrypt(want2[:], pt)
	if !bytes.Equal(dst[:], want2[:]) {
		t.Fatalf("aesEncBlock = %x, crypto/aes = %x", dst[:], want2[:])
	}
}

func BenchmarkAesEncBlock(b *testing.B) {
	key := make([]byte, 16)
	for i := range key {
		key[i] = byte(i)
	}
	ks := expandKey128(key)
	var src, dst [16]byte
	for i := range src {
		src[i] = byte(i * 3)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		aesEncBlock(&dst, &src, ks)
	}
}
