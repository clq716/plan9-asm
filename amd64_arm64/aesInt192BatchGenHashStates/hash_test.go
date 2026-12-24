//go:build amd64 || arm64

// Differential test of the matrixorigin hashtable AES hash kernels against a
// pure Go mirror of the kernel AES chains (AESENC round = FIPS-197 round:
// SubBytes + ShiftRows + MixColumns + AddRoundKey; in Plan 9 asm VEX syntax
// VAESENC rk, state, dst has src3 as the state and the memory operand as the
// round key).
// Kernel contract: length must be >= 1 (the loop uses the LOOP
// instruction, which wraps on zero; upstream callers pass non-empty batches).
package hashtable

import (
	"encoding/binary"
	"math/rand"
	"testing"
	"unsafe"
)

var cryptedPi = [128]byte{
	0x7c, 0x08, 0x11, 0x3c, 0xb9, 0x33, 0x22, 0x82, 0xda, 0x73, 0xe8, 0xdd, 0x4a, 0x2f, 0xb3, 0xd2,
	0xdb, 0xbc, 0x17, 0xdd, 0xc7, 0x2f, 0x9c, 0xae, 0xfc, 0x69, 0x15, 0x1a, 0x44, 0x10, 0x91, 0x85,
	0xc9, 0xb5, 0xff, 0x4f, 0x79, 0x7d, 0x08, 0x47, 0x45, 0x44, 0x41, 0x65, 0xf5, 0xc8, 0xb6, 0xb7,
	0x8d, 0x8f, 0x30, 0xbb, 0xda, 0x0e, 0x26, 0xfd, 0x13, 0x5a, 0x56, 0xbc, 0x67, 0xfc, 0xde, 0x3d,
	0x10, 0x4f, 0x54, 0x23, 0x02, 0xd5, 0xc1, 0xe4, 0x2b, 0x19, 0xc3, 0x25, 0x57, 0xe0, 0x40, 0xaf,
	0xe9, 0x82, 0x63, 0xa1, 0xb9, 0x8a, 0x1d, 0x28, 0xcf, 0xa6, 0x63, 0x3b, 0x90, 0x0c, 0xc1, 0xdd,
	0x72, 0xdf, 0xe8, 0x03, 0xd6, 0x3a, 0x2d, 0x85, 0xeb, 0x1d, 0x01, 0xd1, 0x57, 0x2b, 0x64, 0xa6,
	0xb9, 0xb6, 0xb7, 0x1c, 0x5a, 0xd2, 0x63, 0x50, 0x6e, 0xe4, 0xe8, 0x41, 0x62, 0x3e, 0x62, 0xb2,
}

var sbox = [256]byte{
	0x63, 0x7c, 0x77, 0x7b, 0xf2, 0x6b, 0x6f, 0xc5, 0x30, 0x01, 0x67, 0x2b, 0xfe, 0xd7, 0xab, 0x76,
	0xca, 0x82, 0xc9, 0x7d, 0xfa, 0x59, 0x47, 0xf0, 0xad, 0xd4, 0xa2, 0xaf, 0x9c, 0xa4, 0x72, 0xc0,
	0xb7, 0xfd, 0x93, 0x26, 0x36, 0x3f, 0xf7, 0xcc, 0x34, 0xa5, 0xe5, 0xf1, 0x71, 0xd8, 0x31, 0x15,
	0x04, 0xc7, 0x23, 0xc3, 0x18, 0x96, 0x05, 0x9a, 0x07, 0x12, 0x80, 0xe2, 0xeb, 0x27, 0xb2, 0x75,
	0x09, 0x83, 0x2c, 0x1a, 0x1b, 0x6e, 0x5a, 0xa0, 0x52, 0x3b, 0xd6, 0xb3, 0x29, 0xe3, 0x2f, 0x84,
	0x53, 0xd1, 0x00, 0xed, 0x20, 0xfc, 0xb1, 0x5b, 0x6a, 0xcb, 0xbe, 0x39, 0x4a, 0x4c, 0x58, 0xcf,
	0xd0, 0xef, 0xaa, 0xfb, 0x43, 0x4d, 0x33, 0x85, 0x45, 0xf9, 0x02, 0x7f, 0x50, 0x3c, 0x9f, 0xa8,
	0x51, 0xa3, 0x40, 0x8f, 0x92, 0x9d, 0x38, 0xf5, 0xbc, 0xb6, 0xda, 0x21, 0x10, 0xff, 0xf3, 0xd2,
	0xcd, 0x0c, 0x13, 0xec, 0x5f, 0x97, 0x44, 0x17, 0xc4, 0xa7, 0x7e, 0x3d, 0x64, 0x5d, 0x19, 0x73,
	0x60, 0x81, 0x4f, 0xdc, 0x22, 0x2a, 0x90, 0x88, 0x46, 0xee, 0xb8, 0x14, 0xde, 0x5e, 0x0b, 0xdb,
	0xe0, 0x32, 0x3a, 0x0a, 0x49, 0x06, 0x24, 0x5c, 0xc2, 0xd3, 0xac, 0x62, 0x91, 0x95, 0xe4, 0x79,
	0xe7, 0xc8, 0x37, 0x6d, 0x8d, 0xd5, 0x4e, 0xa9, 0x6c, 0x56, 0xf4, 0xea, 0x65, 0x7a, 0xae, 0x08,
	0xba, 0x78, 0x25, 0x2e, 0x1c, 0xa6, 0xb4, 0xc6, 0xe8, 0xdd, 0x74, 0x1f, 0x4b, 0xbd, 0x8b, 0x8a,
	0x70, 0x3e, 0xb5, 0x66, 0x48, 0x03, 0xf6, 0x0e, 0x61, 0x35, 0x57, 0xb9, 0x86, 0xc1, 0x1d, 0x9e,
	0xe1, 0xf8, 0x98, 0x11, 0x69, 0xd9, 0x8e, 0x94, 0x9b, 0x1e, 0x87, 0xe9, 0xce, 0x55, 0x28, 0xdf,
	0x8c, 0xa1, 0x89, 0x0d, 0xbf, 0xe6, 0x42, 0x68, 0x41, 0x99, 0x2d, 0x0f, 0xb0, 0x54, 0xbb, 0x16,
}

func gmul(a, b byte) byte {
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

// aesEncRound is one AESENC: SubBytes + ShiftRows + MixColumns + AddRoundKey.
func aesEncRound(s *[16]byte, rk *[16]byte) {
	var t [16]byte
	for c := 0; c < 4; c++ {
		for r := 0; r < 4; r++ {
			t[4*c+r] = sbox[s[4*((c+r)%4)+r]]
		}
	}
	var o [16]byte
	for c := 0; c < 4; c++ {
		a0, a1, a2, a3 := t[4*c], t[4*c+1], t[4*c+2], t[4*c+3]
		o[4*c] = gmul(a0, 2) ^ gmul(a1, 3) ^ a2 ^ a3
		o[4*c+1] = a0 ^ gmul(a1, 2) ^ gmul(a2, 3) ^ a3
		o[4*c+2] = a0 ^ a1 ^ gmul(a2, 2) ^ gmul(a3, 3)
		o[4*c+3] = gmul(a0, 3) ^ a1 ^ a2 ^ gmul(a3, 2)
	}
	for j := 0; j < 16; j++ {
		s[j] = o[j] ^ rk[j]
	}
}

func rkFrom(words []uint64, off int) [16]byte {
	var rk [16]byte
	binary.LittleEndian.PutUint64(rk[0:], words[off])
	binary.LittleEndian.PutUint64(rk[8:], words[off+1])
	return rk
}

func swapQ(s *[16]byte) [16]byte {
	var x [16]byte
	binary.LittleEndian.PutUint64(x[0:], binary.LittleEndian.Uint64(s[8:]))
	binary.LittleEndian.PutUint64(x[8:], binary.LittleEndian.Uint64(s[0:]))
	return x
}

// ref192 mirrors aesInt192BatchGenHashStates per 3-word row.
func ref192(data *[3]uint64, states *[3]uint64, length int) {
		var X0, X1, X2, X3, X4, X5, X6, X7 [16]byte
	copy(X0[:], cryptedPi[0:16])
	copy(X1[:], cryptedPi[16:32])
	copy(X2[:], cryptedPi[32:48])
	copy(X3[:], cryptedPi[48:64])
	copy(X4[:], cryptedPi[64:80])
	copy(X5[:], cryptedPi[80:96])
	copy(X6[:], cryptedPi[96:112])
	copy(X7[:], cryptedPi[112:128])
	aesEncRound(&X3, &X2) // VAESENC X2, X3, X3
	aesEncRound(&X6, &X7) // VAESENC X7, X6, X6
	for i := 0; i < length; i++ {
		dw := unsafe.Slice((*uint64)(unsafe.Pointer(data)), 3*length)
		w := dw[3*i : 3*i+3]
		var X8, X9, X10, X11 [16]byte
		copy(X8[:], X0[:])
		copy(X10[:], X4[:])
		r0 := rkFrom(w, 0)
		aesEncRound(&X8, &r0) // VAESENC 0x00(SI), X0, X8
		aesEncRound(&X10, &r0)
		copy(X9[:], X1[:])
		copy(X11[:], X5[:])
		r1 := rkFrom(w, 1) // 0x08(SI) = w1,w2 (row is 24 bytes)
		aesEncRound(&X9, &r1)
		aesEncRound(&X11, &r1)
		aesEncRound(&X9, &X8)
		aesEncRound(&X9, &X3)
		aesEncRound(&X9, &X9)
		aesEncRound(&X9, &X9)
		x8s := swapQ(&X9)
		for j := 0; j < 16; j++ {
			X9[j] ^= x8s[j]
		}
		aesEncRound(&X10, &X11)
		aesEncRound(&X10, &X6)
		st := unsafe.Slice((*uint64)(unsafe.Pointer(states)), 3*length)
	st[3*i] = binary.LittleEndian.Uint64(X9[0:])
		st[3*i+1] = binary.LittleEndian.Uint64(X10[0:])
		st[3*i+2] = binary.LittleEndian.Uint64(X10[8:])
	}
}

// ref256 mirrors aesInt256BatchGenHashStates per 4-word row.
func ref256(data *[4]uint64, states *[3]uint64, length int) {
		var X0, X1, X2, X3, X4, X5, X6, X7 [16]byte
	copy(X0[:], cryptedPi[0:16])
	copy(X1[:], cryptedPi[16:32])
	copy(X2[:], cryptedPi[32:48])
	copy(X3[:], cryptedPi[48:64])
	copy(X4[:], cryptedPi[64:80])
	copy(X5[:], cryptedPi[80:96])
	copy(X6[:], cryptedPi[96:112])
	copy(X7[:], cryptedPi[112:128])
	aesEncRound(&X3, &X2)
	aesEncRound(&X6, &X7)
	for i := 0; i < length; i++ {
		dw := unsafe.Slice((*uint64)(unsafe.Pointer(data)), 4*length)
		w := dw[4*i : 4*i+4]
		var X8, X9, X10, X11 [16]byte
		copy(X8[:], X0[:])
		copy(X10[:], X4[:])
		r0 := rkFrom(w, 0)
		aesEncRound(&X8, &r0)
		aesEncRound(&X10, &r0)
		copy(X9[:], X1[:])
		copy(X11[:], X5[:])
		r2 := rkFrom(w, 2) // 0x10(SI) = w2,w3
		aesEncRound(&X9, &r2)
		aesEncRound(&X11, &r2)
		aesEncRound(&X9, &X8)
		aesEncRound(&X9, &X3)
		aesEncRound(&X9, &X9)
		aesEncRound(&X9, &X9)
		x8s := swapQ(&X9)
		for j := 0; j < 16; j++ {
			X9[j] ^= x8s[j]
		}
		aesEncRound(&X10, &X11)
		aesEncRound(&X10, &X6)
		st := unsafe.Slice((*uint64)(unsafe.Pointer(states)), 3*length)
	st[3*i] = binary.LittleEndian.Uint64(X9[0:])
		st[3*i+1] = binary.LittleEndian.Uint64(X10[0:])
		st[3*i+2] = binary.LittleEndian.Uint64(X10[8:])
	}
}

// ref320 mirrors aesInt320BatchGenHashStates per 5-word row.
func ref320(data *[5]uint64, states *[3]uint64, length int) {
		var X0, X1, X2, X3, X4, X5, X6, X7 [16]byte
	copy(X0[:], cryptedPi[0:16])
	copy(X1[:], cryptedPi[16:32])
	copy(X2[:], cryptedPi[32:48])
	copy(X3[:], cryptedPi[48:64])
	copy(X4[:], cryptedPi[64:80])
	copy(X5[:], cryptedPi[80:96])
	copy(X6[:], cryptedPi[96:112])
	copy(X7[:], cryptedPi[112:128])
	for i := 0; i < length; i++ {
		dw := unsafe.Slice((*uint64)(unsafe.Pointer(data)), 5*length)
		w := dw[5*i : 5*i+5]
		var X8, X9, X10, X11, X12, X13 [16]byte
		copy(X8[:], X0[:])
		copy(X11[:], X4[:])
		r0 := rkFrom(w, 0)
		aesEncRound(&X8, &r0)  // 0x00(SI)
		aesEncRound(&X11, &r0)
		copy(X9[:], X1[:])
		copy(X12[:], X5[:])
		r2 := rkFrom(w, 2) // 0x10(SI) = w2,w3
		aesEncRound(&X9, &r2)
		aesEncRound(&X12, &r2)
		copy(X10[:], X3[:])
		copy(X13[:], X6[:])
		r3 := rkFrom(w, 3) // 0x18(SI) = w3,w4
		aesEncRound(&X10, &r3)
		aesEncRound(&X13, &r3)
		aesEncRound(&X8, &X10) // VAESENC X10, X8, X8
		aesEncRound(&X9, &X2)  // VAESENC X2, X9, X9
		aesEncRound(&X8, &X9)
		aesEncRound(&X8, &X8)
		aesEncRound(&X8, &X8)
		x9s := swapQ(&X8)
		for j := 0; j < 16; j++ {
			X8[j] ^= x9s[j]
		}
		aesEncRound(&X11, &X12) // VAESENC X12, X11, X11
		aesEncRound(&X13, &X7)  // VAESENC X7, X13, X13
		aesEncRound(&X11, &X13)
		st := unsafe.Slice((*uint64)(unsafe.Pointer(states)), 3*length)
	st[3*i] = binary.LittleEndian.Uint64(X8[0:])
		st[3*i+1] = binary.LittleEndian.Uint64(X11[0:])
		st[3*i+2] = binary.LittleEndian.Uint64(X11[8:])
	}
}

func TestAesInt192BatchGenHashStates(t *testing.T) {
	prng := rand.New(rand.NewSource(31))
	for _, n := range []int{1, 2, 3, 7, 8, 16, 64} {
		var data [64][3]uint64
		var got [64][3]uint64
		var want [64][3]uint64
		for i := 0; i < n; i++ {
			for k := 0; k < 3; k++ {
				data[i][k] = prng.Uint64()
			}
		}
		aesInt192BatchGenHashStates(&data[0], &got[0], n)
		ref192(&data[0], &want[0], n)
		for i := 0; i < n; i++ {
			if got[i] != want[i] {
				t.Fatalf("n=%d i=%d: got %v, want %v", n, i, got[i], want[i])
			}
		}
	}
}



func BenchmarkAesInt192BatchGenHashStates(b *testing.B) {
	var data [64][3]uint64
	var states [64][3]uint64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		aesInt192BatchGenHashStates(&data[0], &states[0], 64)
	}
}


