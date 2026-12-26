package x25519

// Elt is a field element, 32 bytes in little-endian order.
type Elt [32]byte

// double replaces the projective point (x,z) on Curve25519 by twice that point.
// All values are taken modulo 2^255-19. Inputs may be any 256-bit value; results
// are below 2^256 but not fully reduced and are the same bytes the amd64 version
// returns. x and z must not alias. The time does not depend on the values.
//
//go:noescape
func double(x, z *Elt)
