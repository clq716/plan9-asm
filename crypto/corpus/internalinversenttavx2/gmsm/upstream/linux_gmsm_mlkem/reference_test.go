// Copyright 2023 The Go Authors. All rights reserved.
// Copyright 2024 The Go Authors. All rights reserved.
// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mlkem.
// Adapted from field.go, field_amd64_test.go, field_mont.go, field_test.go, mlkem768.go.

//go:build amd64 && !purego

package mlkem

import (
	mathrand "math/rand/v2"
)

func fieldReduceOnce(a uint16) fieldElement {
	x := a - q
	// If x underflowed, then x >= 2¹⁶ - q > 2¹⁵, so the top bit is set.
	x += (x >> 15) * q
	return fieldElement(x)
}

func fieldAdd(a, b fieldElement) fieldElement {
	x := uint16(a + b)
	return fieldReduceOnce(x)
}

func fieldSub(a, b fieldElement) fieldElement {
	x := uint16(a - b + q)
	return fieldReduceOnce(x)
}

type ringElement [n]fieldElement

func randomRingElement() ringElement {
	var r ringElement
	for i := range r {
		r[i] = fieldElement(mathrand.IntN(q))
	}
	return r
}

func asmInverseReference(f *nttElement) {
	internalMontInverseNTT(f)
}

const q = 3329

func fieldMontReduce(a uint32) fieldElement {
	t := uint16(a) * qNegInv
	return fieldReduceOnce(uint16((a + uint32(t)*q) >> 16))
}

func fieldMontMul(a, b fieldElement) fieldElement {
	x := uint32(a) * uint32(b)
	return fieldMontReduce(x)
}

func fieldMontMulSub(a, b, c fieldElement) fieldElement {
	return fieldMontMul(a, fieldSub(b, c))
}

func internalMontNTT(f *ringElement) {
	k := 1
	for len := 128; len >= 2; len /= 2 {
		for start := 0; start < 256; start += 2 * len {
			zeta := zetasMontgomery[k]
			k++
			// Bounds check elimination hint.
			f, flen := f[start:start+len], f[start+len:start+len+len]
			for j := 0; j < len; j++ {
				t := fieldMontMul(zeta, flen[j])
				flen[j] = fieldSub(f[j], t)
				f[j] = fieldAdd(f[j], t)
			}
		}
	}
}

func internalMontInverseNTT(f *nttElement) {
	k := 127
	for len := 2; len <= 128; len *= 2 {
		for start := 0; start < 256; start += 2 * len {
			zeta := zetasMontgomery[k]
			k--
			// Bounds check elimination hint.
			f, flen := f[start:start+len], f[start+len:start+len+len]
			for j := 0; j < len; j++ {
				t := f[j]
				f[j] = fieldAdd(t, flen[j])
				flen[j] = fieldMontMulSub(zeta, flen[j], t)
			}
		}
	}
	for i := range f {
		f[i] = fieldMontMul(f[i], 1441) // 1441 = 128⁻¹ mod q * r^2 mod q
	}
}

const qNegInv = 3327 // -q⁻¹ mod 2¹⁶ = 2¹⁶ - q⁻¹
