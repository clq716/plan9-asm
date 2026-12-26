package x448

// Elt is a field element, 56 bytes in little-endian order.
type Elt [56]byte

// mulA24 sets z = 39082*x mod 2^448-2^224-1, where 39082 = (A+2)/4 for Curve448.
// Operands may be any 448-bit value, the result is below 2^448 but not fully
// reduced: it is the same representative the amd64 version returns. z may alias x.
// The running time does not depend on the values.
//
//go:noescape
func mulA24(z, x *Elt)
