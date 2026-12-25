package fp25519

// Elt is a field element, 32 bytes in little-endian order.
type Elt [32]byte

// mulArm64 sets z = x*y mod 2^255-19. Inputs may be any 256-bit value; the
// result is below 2^256 but not necessarily fully reduced, and is the same
// representative the amd64 version returns. z may alias x and y.
//
//go:noescape
func mulArm64(z, x, y *Elt)
