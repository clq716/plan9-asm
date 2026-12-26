// Reference declarations extracted from the upstream Go files listed below.
package p751

import bits "math/bits"

// types.go:33
type Fp [FpMaxWords]uint64

// params.go:21
var P751 = Fp{
	0xffffffffffffffff, 0xffffffffffffffff, 0xffffffffffffffff,
	0xffffffffffffffff, 0xffffffffffffffff, 0xeeafffffffffffff,
	0xe3ec968549f878a8, 0xda959b1a13f7cc76, 0x084e9867d6ebe876,
	0x8562b5045cb25748, 0x0e12909f97badc66, 0x00006fe5d541f71c,
}

// arith_generic.go:176
func reference(x *Fp) {
	var borrow, mask uint64
	for i := 0; i < FpWords; i++ {
		x[i], borrow = bits.Sub64(x[i], P751[i], borrow)
	}

	// Sets all bits if borrow = 1
	mask = 0 - borrow
	borrow = 0
	for i := 0; i < FpWords; i++ {
		x[i], borrow = bits.Add64(x[i], P751[i]&mask, borrow)
	}
}

// types.go:5
const FpMaxWords = 12

// params.go:12
const FpWords = 12
