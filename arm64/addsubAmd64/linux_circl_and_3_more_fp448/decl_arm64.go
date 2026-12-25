package fp448

// Elt is a field element, 56 bytes in little-endian order.
type Elt [56]byte

// addsub sets x, y = x+y, x-y mod 2^448-2^224-1. Operands may be any 448-bit value, the results are below 2^448 but not fully
// reduced: they are the same representatives the amd64 version returns. x and y must not
// alias.
// The running time does not depend on the values.
//
//go:noescape
func addsub(x, y *Elt)
