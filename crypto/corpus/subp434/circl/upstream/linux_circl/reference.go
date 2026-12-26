// Reference declarations extracted from the upstream Go files listed below.
package p434

import bits "math/bits"

// types.go:33
type Fp [FpMaxWords]uint64

// arith_generic.go:39
func reference(z, x, y *Fp) {
	var borrow uint64

	for i := 0; i < FpWords; i++ {
		z[i], borrow = bits.Sub64(x[i], y[i], borrow)
	}

	mask := uint64(0 - borrow)
	borrow = 0

	for i := 0; i < FpWords; i++ {
		z[i], borrow = bits.Add64(z[i], P434x2[i]&mask, borrow)
	}
}

// types.go:5
const FpMaxWords = 12

// params.go:12
const FpWords = 7

// params.go:26
var P434x2 = Fp{
	0xFFFFFFFFFFFFFFFE, 0xFFFFFFFFFFFFFFFF, 0xFFFFFFFFFFFFFFFF, 0xFB82ECF5C5FFFFFF,
	0xF78CB8F062B15D47, 0xD9F8BFAD038A40AC, 0x4683E4E2EE688,
}
