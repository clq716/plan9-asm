// Reference declarations extracted from the upstream Go files listed below.
package p751

// types.go:33
type Fp [FpMaxWords]uint64

// arith_generic.go:69
func reference(x, y *Fp, mask uint8) {
	var tmp, mask64 uint64

	mask64 = 0 - uint64(mask)
	for i := 0; i < FpWords; i++ {
		tmp = mask64 & (x[i] ^ y[i])
		x[i] = tmp ^ x[i]
		y[i] = tmp ^ y[i]
	}
}

// types.go:5
const FpMaxWords = 12

// params.go:12
const FpWords = 12
