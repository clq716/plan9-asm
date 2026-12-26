package fp25519

// Elt is a field element, 32 bytes in little-endian order.
type Elt [32]byte

// modp replaces *z, any 256-bit value, by the unique value below 2^255-19 that is
// congruent to it. The running time does not depend on the value.
//
//go:noescape
func modp(z *Elt)
