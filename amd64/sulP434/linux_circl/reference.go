// Upstream declarations and Go fallback from params.go and arith_generic.go.
package p434

import "math/bits"

type Fp [12]uint64
type FpX2 [24]uint64

const FpWords = 7

var P434 = Fp{
	0xFFFFFFFFFFFFFFFF, 0xFFFFFFFFFFFFFFFF, 0xFFFFFFFFFFFFFFFF, 0xFDC1767AE2FFFFFF,
	0x7BC65C783158AEA3, 0x6CFC5FD681C52056, 0x2341F27177344,
}

func reference(z, x, y *FpX2) {
	var borrow, mask uint64
	for i := 0; i < 2*FpWords; i++ {
		z[i], borrow = bits.Sub64(x[i], y[i], borrow)
	}

	// Sets all bits if borrow = 1
	mask = 0 - borrow
	borrow = 0
	for i := FpWords; i < 2*FpWords; i++ {
		z[i], borrow = bits.Add64(z[i], P434[i-FpWords]&mask, borrow)
	}
}
