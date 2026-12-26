package fp25519

// Elt is a field element, 32 bytes in little-endian order.
type Elt [32]byte

// cmov copies *y to *x if n is not zero and leaves *x unchanged otherwise.
// *x is written either way. x may equal y. The running time and the memory access
// pattern do not depend on n.
//
//go:noescape
func cmov(x, y *Elt, n uint)
