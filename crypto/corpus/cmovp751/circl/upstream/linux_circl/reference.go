// Reference declarations extracted from the upstream Go files listed below.
package p751

// types.go:33
type Fp [FpMaxWords]uint64

// arith_generic.go:57
func reference(x, y *Fp, choice uint8) {
	mask := 0 - uint64(choice)
	for i := 0; i < FpWords; i++ {
		x[i] ^= mask & (x[i] ^ y[i])
	}
}

// types.go:5
const FpMaxWords = 12

// params.go:12
const FpWords = 12
