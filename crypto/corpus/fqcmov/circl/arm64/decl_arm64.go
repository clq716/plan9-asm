package fourq

// Fq is an element of GF((2^127-1)^2), 32 bytes in little-endian order.
type Fq [32]byte

// fqCmov copies *a to *c if b is not zero and leaves *c unchanged otherwise. *c is written
// either way. a may be c.
// The running time and the memory access pattern do not depend on b.
//
//go:noescape
func fqCmov(c, a *Fq, b int)
