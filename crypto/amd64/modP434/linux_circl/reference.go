// Reference declarations extracted from the upstream Go files listed below.
package p434

import bits "math/bits"

// types.go:33
type Fp [FpMaxWords]uint64

// arith_generic.go:176
func reference(x *Fp) {
	var borrow, mask uint64
	for i := 0; i < FpWords; i++ {
		x[i], borrow = bits.Sub64(x[i], P434[i], borrow)
	}

	// Sets all bits if borrow = 1
	mask = 0 - borrow
	borrow = 0
	for i := 0; i < FpWords; i++ {
		x[i], borrow = bits.Add64(x[i], P434[i]&mask, borrow)
	}
}

// types.go:5
const FpMaxWords = 12

// params.go:12
const FpWords = 7

// params.go:20
var P434 = Fp{
	0xFFFFFFFFFFFFFFFF, 0xFFFFFFFFFFFFFFFF, 0xFFFFFFFFFFFFFFFF, 0xFDC1767AE2FFFFFF,
	0x7BC65C783158AEA3, 0x6CFC5FD681C52056, 0x2341F27177344,
}
