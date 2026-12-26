package csidh

// fp is an element of the CSIDH-512 field, eight words, least significant first.
type fp [8]uint64

// cswap512NEON exchanges *x and *y if choice is 1 and leaves them unchanged if choice is 0.
// Both are written either way. No other choice is allowed. x may be y.
// The running time and the memory access pattern do not depend on choice.
//
//go:noescape
func cswap512NEON(x, y *fp, choice uint8)
