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

const encodingSize20 = n * 20 / 8 // encoding size for bitlen=20

func bitPackSignedTwoPower19Generic(dst []byte, f *ringElement) {
	const r = 524288 // 2^19
	for i := 0; i < n; i += 4 {
		var x1, x2 uint64
		x1 = uint64(fieldSub(r, f[i]))
		x1 |= uint64(fieldSub(r, f[i+1])) << 20
		x1 |= uint64(fieldSub(r, f[i+2])) << 40
		x2 = uint64(fieldSub(r, f[i+3]))
		x1 |= x2 << 60
		x2 >>= 4

		dst[9] = uint8(x2 >> 8)
		dst[8] = uint8(x2)
		dst[0] = uint8(x1)
		dst[1] = uint8(x1 >> 8)
		dst[2] = uint8(x1 >> 16)
		dst[3] = uint8(x1 >> 24)
		dst[4] = uint8(x1 >> 32)
		dst[5] = uint8(x1 >> 40)
		dst[6] = uint8(x1 >> 48)
		dst[7] = uint8(x1 >> 56)
		dst = dst[10:]
	}
}

func bitUnpackSignedTwoPower19Generic(b []byte, f *ringElement) {
	const bitsMask = 0xFFFFF // 2^20-1
	const r = 524288         // 2^19
	for i := 0; i < n; i += 4 {
		x2 := (uint64(b[9]) << 8) | uint64(b[8])
		x1 := uint64(b[0]) | (uint64(b[1]) << 8) | (uint64(b[2]) << 16) | (uint64(b[3]) << 24) | (uint64(b[4]) << 32) | (uint64(b[5]) << 40) | (uint64(b[6]) << 48) | (uint64(b[7]) << 56)

		b = b[10:]
		f[i] = fieldSub(r, fieldElement(x1&bitsMask))
		f[i+1] = fieldSub(r, fieldElement((x1>>20)&bitsMask))
		f[i+2] = fieldSub(r, fieldElement((x1>>40)&bitsMask))
		f[i+3] = fieldSub(r, fieldElement((x1>>60 | (x2 << 4 & bitsMask))))
	}
}

func bitPackSignedTwoPower19Generic_(f ringElement) [encodingSize20]byte {
	var buf [encodingSize20]byte
	bitPackSignedTwoPower19Generic(buf[:], &f)
	return buf
}

var benchmarkBitUnpackSink ringElement
