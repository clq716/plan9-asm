package fp448

// Elt is a field element, 56 bytes in little-endian order.
type Elt [56]byte

// mul sets z = x*y mod 2^448-2^224-1. Operands may be any 448-bit value, the result is below 2^448 but not fully
// reduced: it is the same representative the amd64 version returns. z may alias
// x and y.
// The running time does not depend on the values.
//
//go:noescape
func mul(z, x, y *Elt)
