// Copyright 2023 The Go Authors. All rights reserved.
// Copyright 2024 The Go Authors. All rights reserved.
// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mlkem.
// Adapted from field.go, field_amd64_test.go, mlkem768.go.

//go:build amd64 && !purego

package mlkem

func fieldReduceOnce(a uint16) fieldElement {
	x := a - q
	// If x underflowed, then x >= 2¹⁶ - q > 2¹⁵, so the top bit is set.
	x += (x >> 15) * q
	return fieldElement(x)
}

func fieldSub(a, b fieldElement) fieldElement {
	x := uint16(a - b + q)
	return fieldReduceOnce(x)
}

func samplePolyCBDGeneric(B []byte, η byte) ringElement {
	var f ringElement
	switch η {
	case 2:
		for i := 0; i < n; i += 2 {
			b := B[i/2]
			b_7, b_6, b_5, b_4 := b>>7, b>>6&1, b>>5&1, b>>4&1
			b_3, b_2, b_1, b_0 := b>>3&1, b>>2&1, b>>1&1, b&1
			f[i] = fieldSub(fieldElement(b_0+b_1), fieldElement(b_2+b_3))
			f[i+1] = fieldSub(fieldElement(b_4+b_5), fieldElement(b_6+b_7))
		}
	case 3:
		for i := 0; i < n; i += 4 {
			j := (i >> 2) * 3

			bits := uint32(B[j]) | uint32(B[j+1])<<8 | uint32(B[j+2])<<16
			for k := range 4 {
				off := 6 * k
				sum := ((bits >> off) & 1) + ((bits >> (off + 1)) & 1) + ((bits >> (off + 2)) & 1)
				sub := ((bits >> (off + 3)) & 1) + ((bits >> (off + 4)) & 1) + ((bits >> (off + 5)) & 1)
				f[i+k] = fieldSub(fieldElement(sum), fieldElement(sub))
			}
		}
	}
	return f
}

var benchCBDSink ringElement

func benchCBDBytes(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i*73 + 29)
	}
	return b
}

const q = 3329
