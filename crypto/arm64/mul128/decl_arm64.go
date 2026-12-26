package cryptonight

// mul128 returns the low and high 64 bits of the unsigned product x*y. All inputs
// are valid. The results come in the opposite order of math/bits.Mul64, which
// the Go compiler inlines and which is therefore faster than a call of this function.
//
//go:noescape
func mul128(x, y uint64) (lo, hi uint64)
