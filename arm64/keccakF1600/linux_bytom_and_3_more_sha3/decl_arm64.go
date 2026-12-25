package sha3

// keccakF1600 applies the 24 rounds of the permutation Keccak-f[1600] to the
// state a in place. Lane (x, y) of FIPS 202 is a[x+5*y].
//
//go:noescape
func keccakF1600(a *[25]uint64)
