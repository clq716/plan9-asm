package fp25519

// Elt is a field element, 32 bytes in little-endian order.
type Elt [32]byte

// addsub sets x, y = x+y, x-y mod 2^255-19. Operands may be any 256-bit value,
// the results are below 2^256 but not fully reduced: they are the same
// representatives the amd64 version returns. With x == y the difference is stored
// last, as on amd64. The running time does not depend on the values.
//
//go:noescape
func addsub(x, y *Elt)
