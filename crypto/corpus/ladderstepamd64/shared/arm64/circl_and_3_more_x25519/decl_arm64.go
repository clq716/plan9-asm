package x25519

// Elt is a field element, 32 bytes in little-endian order.
type Elt [32]byte

// ladderStep performs one combined step of the Montgomery ladder for Curve25519
// on w = (x1,x2,z2,x3,z3), where x1 is the affine difference of the two points:
// (x3,z3) becomes the sum of (x2,z2) and (x3,z3), and (x2,z2) becomes twice the
// old (x2,z2) for b == 0 or twice the old (x3,z3) for any other b.
// All values are taken modulo 2^255-19. Inputs may be any 256-bit value; results
// are below 2^256 but not fully reduced and are the same bytes the amd64 version
// returns. w[0] is not written. The time does not depend on b or on the values.
//
//go:noescape
func ladderStep(w *[5]Elt, b uint)
