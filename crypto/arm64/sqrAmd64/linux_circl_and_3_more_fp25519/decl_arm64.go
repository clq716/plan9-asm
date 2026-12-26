package fp25519

// Elt is a field element, 32 bytes in little-endian order.
type Elt [32]byte

// sqr sets z = x*x mod 2^255-19. Operands may be any 256-bit value, the result is below 2^256 but not fully
// reduced: it is the same representative the amd64 version returns. z may alias x.
// The running time does not depend on the values.
//
//go:noescape
func sqr(z, x *Elt)
