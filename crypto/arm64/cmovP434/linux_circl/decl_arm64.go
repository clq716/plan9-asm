package p434

const FpMaxWords = 12

// Fp holds a 448-bit number in its first seven words, least significant first.
type Fp [FpMaxWords]uint64

// cmovP434 copies the first seven words of *y to *x if choice is 1 and leaves *x unchanged if
// choice is 0. *x is written either way. No other choice is allowed. x may be y.
// The running time and the memory access pattern do not depend on choice.
//
//go:noescape
func cmovP434(x, y *Fp, choice uint8)
