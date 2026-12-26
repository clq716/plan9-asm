package fp25519

// Elt is a field element, 32 bytes in little-endian order.
type Elt [32]byte

// cswap exchanges *x and *y if n is not zero and leaves them unchanged otherwise.
// Both are written either way. x may equal y. The running time and the memory access
// pattern do not depend on n.
//
//go:noescape
func cswap(x, y *Elt, n uint)
