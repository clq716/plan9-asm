// Copyright 2025 Sun Yimin. All rights reserved.
// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mldsa.
// Adapted from encoder.go, encoder_amd64_test.go, field.go, field_test.go, mldsa44.go.

//go:build amd64 && !purego

package mldsa

import (
	mathrand "math/rand/v2"
)

func fieldReduceOnce(a uint32) fieldElement {
	x := a - q
	// If x underflowed, then x >= 2^32 - q > 2^31, so the top bit is set.
	x += (x >> 31) * q
	return fieldElement(x)
}

func fieldSub(a, b fieldElement) fieldElement {
	x := uint32(a - b + q)
	return fieldReduceOnce(x)
}

func randomRingElement() ringElement {
	var r ringElement
	for i := range r {
		r[i] = fieldElement(mathrand.IntN(q))
	}
	return r
}

const q = 8380417 // 2²³ - 2¹³ + 1

const encodingSize18 = n * 18 / 8 // encoding size for bitlen=18

func bitPackSignedTwoPower17Generic(dst []byte, f *ringElement) {
	const r = 131072 // 2^17
	for i := 0; i < n; i += 4 {
		var x1, x2 uint64
		x1 = uint64(fieldSub(r, f[i]))
		x1 |= uint64(fieldSub(r, f[i+1])) << 18
		x1 |= uint64(fieldSub(r, f[i+2])) << 36
		x2 = uint64(fieldSub(r, f[i+3]))
		x1 |= x2 << 54
		x2 >>= 10

		dst[8] = uint8(x2)
		dst[0] = uint8(x1)
		dst[1] = uint8(x1 >> 8)
		dst[2] = uint8(x1 >> 16)
		dst[3] = uint8(x1 >> 24)
		dst[4] = uint8(x1 >> 32)
		dst[5] = uint8(x1 >> 40)
		dst[6] = uint8(x1 >> 48)
		dst[7] = uint8(x1 >> 56)
		dst = dst[9:]
	}
}

func bitUnpackSignedTwoPower17Generic(b []byte, f *ringElement) {
	const bitsMask = 0x3FFFF // 2^18-1
	const r = 131072         // 2^17
	for i := 0; i < n; i += 4 {
		x2 := uint64(b[8])
		x1 := uint64(b[0]) | (uint64(b[1]) << 8) | (uint64(b[2]) << 16) | (uint64(b[3]) << 24) | (uint64(b[4]) << 32) | (uint64(b[5]) << 40) | (uint64(b[6]) << 48) | (uint64(b[7]) << 56)
		b = b[9:]

		f[i] = fieldSub(r, fieldElement(x1&bitsMask))
		f[i+1] = fieldSub(r, fieldElement((x1>>18)&bitsMask))
		f[i+2] = fieldSub(r, fieldElement((x1>>36)&bitsMask))
		f[i+3] = fieldSub(r, fieldElement((x1>>54 | (x2 << 10 & bitsMask))))
	}
}

func bitPackSignedTwoPower17Generic_(f ringElement) [encodingSize18]byte {
	var buf [encodingSize18]byte
	bitPackSignedTwoPower17Generic(buf[:], &f)
	return buf
}

var benchmarkBitUnpackSink ringElement
