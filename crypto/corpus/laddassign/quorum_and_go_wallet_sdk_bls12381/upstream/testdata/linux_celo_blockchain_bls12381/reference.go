// Reference declarations extracted from the upstream Go files listed below.
package bls12381

import bits "math/bits"

// field_element.go:12
type fe /***			***/ [fpNumberOfLimbs]uint64

// fp_fallback.go:76
func reference(z, y *fe) {
	var carry uint64

	z[0], carry = bits.Add64(z[0], y[0], 0)
	z[1], carry = bits.Add64(z[1], y[1], carry)
	z[2], carry = bits.Add64(z[2], y[2], carry)
	z[3], carry = bits.Add64(z[3], y[3], carry)
	z[4], carry = bits.Add64(z[4], y[4], carry)
	z[5], _ = bits.Add64(z[5], y[5], carry)
}

// bls12_381.go:3
const fpNumberOfLimbs = 6
