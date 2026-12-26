package p434

const FpMaxWords = 12

// FpX2 holds an 896-bit number in its first 14 words.
type FpX2 [2 * FpMaxWords]uint64

// adlP434 sets z = x+y mod 2^896. Only the first 14 words of the arrays are read and
// written. z may be x or y, any other overlap is not allowed.
// The running time does not depend on the values.
//
//go:noescape
func adlP434(z, x, y *FpX2)
