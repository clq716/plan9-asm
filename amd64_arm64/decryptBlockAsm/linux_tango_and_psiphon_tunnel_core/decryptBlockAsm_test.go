package aes

import (
	"bytes"
	"crypto/aes"
	"encoding/hex"
	"testing"
	"unsafe"
)

var sbox = [256]byte{
	0x63, 0x7c, 0x77, 0x7b, 0xf2, 0x6b, 0x6f, 0xc5, 0x30, 0x01, 0x67, 0x2b, 0xfe, 0xd7, 0xab, 0x76, 0xca, 0x82, 0xc9, 0x7d, 0xfa, 0x59, 0x47, 0xf0, 0xad, 0xd4, 0xa2, 0xaf, 0x9c, 0xa4, 0x72, 0xc0, 0xb7, 0xfd, 0x93, 0x26, 0x36, 0x3f, 0xf7, 0xcc, 0x34, 0xa5, 0xe5, 0xf1, 0x71, 0xd8, 0x31, 0x15, 0x04, 0xc7, 0x23, 0xc3, 0x18, 0x96, 0x05, 0x9a, 0x07, 0x12, 0x80, 0xe2, 0xeb, 0x27, 0xb2, 0x75, 0x09, 0x83, 0x2c, 0x1a, 0x1b, 0x6e, 0x5a, 0xa0, 0x52, 0x3b, 0xd6, 0xb3, 0x29, 0xe3, 0x2f, 0x84, 0x53, 0xd1, 0x00, 0xed, 0x20, 0xfc, 0xb1, 0x5b, 0x6a, 0xcb, 0xbe, 0x39, 0x4a, 0x4c, 0x58, 0xcf, 0xd0, 0xef, 0xaa, 0xfb, 0x43, 0x4d, 0x33, 0x85, 0x45, 0xf9, 0x02, 0x7f, 0x50, 0x3c, 0x9f, 0xa8, 0x51, 0xa3, 0x40, 0x8f, 0x92, 0x9d, 0x38, 0xf5, 0xbc, 0xb6, 0xda, 0x21, 0x10, 0xff, 0xf3, 0xd2, 0xcd, 0x0c, 0x13, 0xec, 0x5f, 0x97, 0x44, 0x17, 0xc4, 0xa7, 0x7e, 0x3d, 0x64, 0x5d, 0x19, 0x73, 0x60, 0x81, 0x4f, 0xdc, 0x22, 0x2a, 0x90, 0x88, 0x46, 0xee, 0xb8, 0x14, 0xde, 0x5e, 0x0b, 0xdb, 0xe0, 0x32, 0x3a, 0x0a, 0x49, 0x06, 0x24, 0x5c, 0xc2, 0xd3, 0xac, 0x62, 0x91, 0x95, 0xe4, 0x79, 0xe7, 0xc8, 0x37, 0x6d, 0x8d, 0xd5, 0x4e, 0xa9, 0x6c, 0x56, 0xf4, 0xea, 0x65, 0x7a, 0xae, 0x08, 0xba, 0x78, 0x25, 0x2e, 0x1c, 0xa6, 0xb4, 0xc6, 0xe8, 0xdd, 0x74, 0x1f, 0x4b, 0xbd, 0x8b, 0x8a, 0x70, 0x3e, 0xb5, 0x66, 0x48, 0x03, 0xf6, 0x0e, 0x61, 0x35, 0x57, 0xb9, 0x86, 0xc1, 0x1d, 0x9e, 0xe1, 0xf8, 0x98, 0x11, 0x69, 0xd9, 0x8e, 0x94, 0x9b, 0x1e, 0x87, 0xe9, 0xce, 0x55, 0x28, 0xdf, 0x8c, 0xa1, 0x89, 0x0d, 0xbf, 0xe6, 0x42, 0x68, 0x41, 0x99, 0x2d, 0x0f, 0xb0, 0x54, 0xbb, 0x16,
}

func gfMul(a, b byte) byte {
	var p byte
	for i := 0; i < 8; i++ {
		if b&1 != 0 {
			p ^= a
		}
		hi := a & 0x80
		a <<= 1
		if hi != 0 {
			a ^= 0x1b
		}
		b >>= 1
	}
	return p
}

func subWord(w uint32) uint32 {
	return uint32(sbox[byte(w>>24)])<<24 | uint32(sbox[byte(w>>16)])<<16 | uint32(sbox[byte(w>>8)])<<8 | uint32(sbox[byte(w)])
}

func rotWord(w uint32) uint32 { return w<<8 | w>>24 }

func invMixColumns(st *[16]byte) {
	for c := 0; c < 4; c++ {
		a0, a1, a2, a3 := st[4*c], st[4*c+1], st[4*c+2], st[4*c+3]
		st[4*c] = gfMul(a0, 0x0e) ^ gfMul(a1, 0x0b) ^ gfMul(a2, 0x0d) ^ gfMul(a3, 0x09)
		st[4*c+1] = gfMul(a0, 0x09) ^ gfMul(a1, 0x0e) ^ gfMul(a2, 0x0b) ^ gfMul(a3, 0x0d)
		st[4*c+2] = gfMul(a0, 0x0d) ^ gfMul(a1, 0x09) ^ gfMul(a2, 0x0e) ^ gfMul(a3, 0x0b)
		st[4*c+3] = gfMul(a0, 0x0b) ^ gfMul(a1, 0x0d) ^ gfMul(a2, 0x09) ^ gfMul(a3, 0x0e)
	}
}

// modelKeyBytes is an independent FIPS-197 key expansion model. enc is the
// forward round-key byte stream; dec is the reverse round-key stream with
// InvMixColumns applied to the middle round keys (the layout AESDEC consumes
// and upstream expandKeyAsm produces in dec).
func modelKeyBytes(key []byte) (enc, dec []byte, nr int) {
	nk := len(key) / 4
	nr = nk + 6
	words := make([]uint32, 4*(nr+1))
	for i := 0; i < nk; i++ {
		words[i] = uint32(key[4*i])<<24 | uint32(key[4*i+1])<<16 | uint32(key[4*i+2])<<8 | uint32(key[4*i+3])
	}
	rcon := byte(1)
	for i := nk; i < len(words); i++ {
		t := words[i-1]
		if i%nk == 0 {
			t = subWord(rotWord(t)) ^ uint32(rcon)<<24
			rcon = gfMul(rcon, 2)
		} else if nk > 6 && i%nk == 4 {
			t = subWord(t)
		}
		words[i] = words[i-nk] ^ t
	}
	enc = make([]byte, 16*(nr+1))
	for i, w := range words {
		enc[4*i] = byte(w >> 24)
		enc[4*i+1] = byte(w >> 16)
		enc[4*i+2] = byte(w >> 8)
		enc[4*i+3] = byte(w)
	}
	dec = make([]byte, 16*(nr+1))
	for r := 0; r <= nr; r++ {
		blk := enc[r*16 : (r+1)*16]
		dst := dec[(nr-r)*16 : (nr-r+1)*16]
		copy(dst, blk)
		if r > 0 && r < nr {
			var tmp [16]byte
			copy(tmp[:], dst)
			invMixColumns(&tmp)
			copy(dst, tmp[:])
		}
	}
	return enc, dec, nr
}

func asmKeySchedules(tb testing.TB, key []byte) (enc, dec []uint32, nr int) {
	tb.Helper()
	n := len(key) + 28
	nr = len(key)/4 + 6
	enc = make([]uint32, n)
	dec = make([]uint32, n)
	expandKeyAsm(nr, &key[0], &enc[0], &dec[0])
	wantEnc, wantDec, wantNr := modelKeyBytes(key)
	if nr != wantNr {
		tb.Fatalf("nr %d want %d", nr, wantNr)
	}
	encBytes := unsafe.Slice((*byte)(unsafe.Pointer(&enc[0])), len(enc)*4)
	decBytes := unsafe.Slice((*byte)(unsafe.Pointer(&dec[0])), len(dec)*4)
	if !bytes.Equal(encBytes, wantEnc) {
		tb.Fatalf("expandKeyAsm enc layout mismatch key=%x got=%x want=%x", key, encBytes, wantEnc)
	}
	if !bytes.Equal(decBytes, wantDec) {
		tb.Fatalf("expandKeyAsm dec layout mismatch key=%x got=%x want=%x", key, decBytes, wantDec)
	}
	return enc, dec, nr
}

func asmEncOnly(tb testing.TB, key []byte) (enc []uint32, nr int) {
	tb.Helper()
	n := len(key) + 28
	nr = len(key)/4 + 6
	enc = make([]uint32, n)
	tmp := make([]uint32, n)
	expandKeyAsm(nr, &key[0], &enc[0], &tmp[0])
	return enc, nr
}

func decodeHex(tb testing.TB, s string) []byte {
	tb.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		tb.Fatalf("bad hex %q: %v", s, err)
	}
	return b
}

func randKey(state *uint64, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		*state = *state*6364136223846793005 + 1442695040888963407
		b[i] = byte(*state >> 33)
	}
	return b
}

func TestDecryptBlockAsm(t *testing.T) {
	vectors := []struct{ name, key, pt, ct string }{
		{"AES-128", "000102030405060708090a0b0c0d0e0f", "00112233445566778899aabbccddeeff", "69c4e0d86a7b0430d8cdb78070b4c55a"},
		{"AES-192", "000102030405060708090a0b0c0d0e0f1011121314151617", "00112233445566778899aabbccddeeff", "dda97ca4864cdfe06eaf70a0ec0d7191"},
		{"AES-256", "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f", "00112233445566778899aabbccddeeff", "8ea2b7ca516745bfeafc49904b496089"},
	}
	for _, v := range vectors {
		key := decodeHex(t, v.key)
		pt := decodeHex(t, v.pt)
		ct := decodeHex(t, v.ct)
		enc, dec, nr := asmKeySchedules(t, key)
		if bytes.Equal(unsafe.Slice((*byte)(unsafe.Pointer(&enc[0])), len(enc)*4), unsafe.Slice((*byte)(unsafe.Pointer(&dec[0])), len(dec)*4)) {
			t.Fatalf("%s: enc and dec key schedules are identical", v.name)
		}
		src := make([]byte, 16)
		copy(src, ct)
		guard := make([]byte, 32)
		for i := range guard {
			guard[i] = 0x5a
		}
		orig := append([]byte(nil), src...)
		decryptBlockAsm(nr, &dec[0], &guard[8], &src[0])
		if !bytes.Equal(guard[8:24], pt) {
			t.Fatalf("%s known answer: got %x want %x", v.name, guard[8:24], pt)
		}
		if !bytes.Equal(guard[:8], bytes.Repeat([]byte{0x5a}, 8)) || !bytes.Equal(guard[24:], bytes.Repeat([]byte{0x5a}, 8)) {
			t.Fatalf("%s wrote outside dst", v.name)
		}
		if !bytes.Equal(src, orig) {
			t.Fatalf("%s modified src", v.name)
		}
		// Wrong entry input: forward encryption schedule must not decrypt.
		var wrong [16]byte
		decryptBlockAsm(nr, &enc[0], &wrong[0], &src[0])
		if bytes.Equal(wrong[:], pt) {
			t.Fatalf("%s: decryptBlockAsm with enc schedule unexpectedly matched plaintext", v.name)
		}
		var again [16]byte
		decryptBlockAsm(nr, &dec[0], &again[0], &src[0])
		if !bytes.Equal(again[:], pt) {
			t.Fatalf("%s repeat mismatch", v.name)
		}
		blk, err := aes.NewCipher(key)
		if err != nil {
			t.Fatal(err)
		}
		var stdWant [16]byte
		blk.Decrypt(stdWant[:], ct)
		if !bytes.Equal(stdWant[:], pt) {
			t.Fatalf("%s stdlib known answer disagrees: %x vs %x", v.name, stdWant[:], pt)
		}
	}

	state := uint64(0xfedcba9876543210)
	for _, keyLen := range []int{16, 24, 32} {
		for k := 0; k < 8; k++ {
			key := randKey(&state, keyLen)
			enc, dec, nr := asmKeySchedules(t, key)
			blk, err := aes.NewCipher(key)
			if err != nil {
				t.Fatal(err)
			}
			for b := 0; b < 4; b++ {
				src := randKey(&state, 16)
				var want [16]byte
				blk.Decrypt(want[:], src)
				guard := make([]byte, 32)
				for i := range guard {
					guard[i] = 0x33
				}
				decryptBlockAsm(nr, &dec[0], &guard[8], &src[0])
				if !bytes.Equal(guard[8:24], want[:]) {
					t.Fatalf("keyLen=%d key=%x block=%x: got %x want %x", keyLen, key, src, guard[8:24], want)
				}
				if !bytes.Equal(guard[:8], bytes.Repeat([]byte{0x33}, 8)) || !bytes.Equal(guard[24:], bytes.Repeat([]byte{0x33}, 8)) {
					t.Fatalf("keyLen=%d wrote outside dst", keyLen)
				}
				var wrong [16]byte
				decryptBlockAsm(nr, &enc[0], &wrong[0], &src[0])
				if bytes.Equal(wrong[:], want[:]) {
					t.Fatalf("keyLen=%d: enc schedule unexpectedly yielded plaintext", keyLen)
				}
				// round-trip using the public API: encrypt under stdlib, decrypt with asm dec schedule
				var cipherText [16]byte
				blk.Encrypt(cipherText[:], want[:])
				var back [16]byte
				decryptBlockAsm(nr, &dec[0], &back[0], &cipherText[0])
				if !bytes.Equal(back[:], want[:]) {
					t.Fatalf("keyLen=%d roundtrip: got %x want %x", keyLen, back, want)
				}
			}
		}
	}
}

var sinkBlock byte

func BenchmarkDecryptBlockAsm(b *testing.B) {
	key := make([]byte, 16)
	_, dec, nr := asmKeySchedules(b, key)
	var src [16]byte
	for i := range src {
		src[i] = byte(i)
	}
	var dst [16]byte
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decryptBlockAsm(nr, &dec[0], &dst[0], &src[0])
	}
	sinkBlock = dst[0]
}
