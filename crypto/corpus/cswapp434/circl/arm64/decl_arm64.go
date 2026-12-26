package p434

const FpMaxWords = 12

// Fp holds a 448-bit number in its first seven words, least significant first.
type Fp [FpMaxWords]uint64

// cswapP434 exchanges the first seven words of *x and *y if choice is 1 and leaves them
// unchanged if choice is 0. Both are written either way. No other choice is allowed.
// x may be y.
// The running time and the memory access pattern do not depend on choice.
//
//go:noescape
func cswapP434(x, y *Fp, choice uint8)
