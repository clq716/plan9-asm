// Reference declarations extracted from the upstream Go files listed below.
package p503

import bits "math/bits"

// types.go:33
type Fp [FpMaxWords]uint64

// params.go:31
var P503x2 = Fp{
	0xFFFFFFFFFFFFFFFE, 0xFFFFFFFFFFFFFFFF, 0xFFFFFFFFFFFFFFFF, 0x57FFFFFFFFFFFFFF,
	0x2610B7B44423CF41, 0x3737ED90F6FCFB5E, 0xC08B8D7BB4EF49A0, 0x0080CDEA83023C3C,
}

// arith_generic.go:16
func reference(z, x, y *Fp) {
	var carry uint64

	// z=x+y % P503
	for i := 0; i < FpWords; i++ {
		z[i], carry = bits.Add64(x[i], y[i], carry)
	}

	// z = z - P503x2
	carry = 0
	for i := 0; i < FpWords; i++ {
		z[i], carry = bits.Sub64(z[i], P503x2[i], carry)
	}

	// if z<0 add P503x2 back
	mask := uint64(0 - carry)
	carry = 0
	for i := 0; i < FpWords; i++ {
		z[i], carry = bits.Add64(z[i], P503x2[i]&mask, carry)
	}
}

// types.go:5
const FpMaxWords = 12

// params.go:12
const FpWords = 8
