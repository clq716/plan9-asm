// Reference declarations extracted from the upstream Go files listed below.
package p751

import bits "math/bits"

// types.go:36
type FpX2 [2 * FpMaxWords]uint64

// arith_generic.go:168
func reference(z, x, y *FpX2) {
	var carry uint64
	for i := 0; i < 2*FpWords; i++ {
		z[i], carry = bits.Add64(x[i], y[i], carry)
	}
}

// types.go:5
const FpMaxWords = 12

// params.go:12
const FpWords = 12
