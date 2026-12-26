package x25519

// Elt is a field element, 32 bytes in little-endian order.
type Elt [32]byte

// mulA24 sets z = 121666*x mod 2^255-19, where 121666 = (A+2)/4 for Curve25519.
// Operands may be any 256-bit value, the result is below 2^256 but not fully
// reduced: it is the same representative the amd64 version returns. z may alias x.
// The running time does not depend on the values.
//
//go:noescape
func mulA24(z, x *Elt)
