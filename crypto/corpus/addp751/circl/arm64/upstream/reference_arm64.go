// Reference declarations extracted from the upstream Go files listed below.
package p751

import bits "math/bits"

// types.go:33
type Fp [FpMaxWords]uint64

// params.go:29
var P751x2 = Fp{
	0xFFFFFFFFFFFFFFFE, 0xFFFFFFFFFFFFFFFF, 0xFFFFFFFFFFFFFFFF,
	0xFFFFFFFFFFFFFFFF, 0xFFFFFFFFFFFFFFFF, 0xDD5FFFFFFFFFFFFF,
	0xC7D92D0A93F0F151, 0xB52B363427EF98ED, 0x109D30CFADD7D0ED,
	0x0AC56A08B964AE90, 0x1C25213F2F75B8CD, 0x0000DFCBAA83EE38,
}

// arith_generic.go:16
func reference(z, x, y *Fp) {
	var carry uint64

	// z=x+y % P751
	for i := 0; i < FpWords; i++ {
		z[i], carry = bits.Add64(x[i], y[i], carry)
	}

	// z = z - P751x2
	carry = 0
	for i := 0; i < FpWords; i++ {
		z[i], carry = bits.Sub64(z[i], P751x2[i], carry)
	}

	// if z<0 add P751x2 back
	mask := uint64(0 - carry)
	carry = 0
	for i := 0; i < FpWords; i++ {
		z[i], carry = bits.Add64(z[i], P751x2[i]&mask, carry)
	}
}

// types.go:5
const FpMaxWords = 12

// params.go:12
const FpWords = 12
