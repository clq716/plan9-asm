// Reference declarations extracted from the upstream Go files listed below.
package bls12381

import bits "math/bits"

// field_element.go:12
type fe /***			***/ [fpNumberOfLimbs]uint64

// fp_fallback.go:171
func reference(z, y *fe) {
	var b uint64
	z[0], b = bits.Sub64(z[0], y[0], 0)
	z[1], b = bits.Sub64(z[1], y[1], b)
	z[2], b = bits.Sub64(z[2], y[2], b)
	z[3], b = bits.Sub64(z[3], y[3], b)
	z[4], b = bits.Sub64(z[4], y[4], b)
	z[5], b = bits.Sub64(z[5], y[5], b)
}

// bls12_381.go:3
const fpNumberOfLimbs = 6
