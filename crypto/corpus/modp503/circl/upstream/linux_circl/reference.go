// Reference declarations extracted from the upstream Go files listed below.
package p503

import bits "math/bits"

// types.go:33
type Fp [FpMaxWords]uint64

// params.go:25
var P503 = Fp{
	0xFFFFFFFFFFFFFFFF, 0xFFFFFFFFFFFFFFFF, 0xFFFFFFFFFFFFFFFF, 0xABFFFFFFFFFFFFFF,
	0x13085BDA2211E7A0, 0x1B9BF6C87B7E7DAF, 0x6045C6BDDA77A4D0, 0x004066F541811E1E,
}

// arith_generic.go:176
func reference(x *Fp) {
	var borrow, mask uint64
	for i := 0; i < FpWords; i++ {
		x[i], borrow = bits.Sub64(x[i], P503[i], borrow)
	}

	// Sets all bits if borrow = 1
	mask = 0 - borrow
	borrow = 0
	for i := 0; i < FpWords; i++ {
		x[i], borrow = bits.Add64(x[i], P503[i]&mask, borrow)
	}
}

// types.go:5
const FpMaxWords = 12

// params.go:12
const FpWords = 8
