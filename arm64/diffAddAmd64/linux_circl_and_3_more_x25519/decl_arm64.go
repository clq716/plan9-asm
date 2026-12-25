package x25519

// Elt is a field element, 32 bytes in little-endian order.
type Elt [32]byte

// diffAdd performs one right-to-left step with a precomputed multiple of the base
// point on w = (mu,x1,z1,x2,z2): it exchanges (x1,z1) and (x2,z2) if b is not zero
// and then replaces (x1,z1) by the differential addition that uses mu. w[3] and
// w[4] keep the exchanged values.
// All values are taken modulo 2^255-19. Inputs may be any 256-bit value; results
// are below 2^256 but not fully reduced and are the same bytes the amd64 version
// returns. w[0] is not written. The time does not depend on b or on the values.
//
//go:noescape
func diffAdd(w *[5]Elt, b uint)
