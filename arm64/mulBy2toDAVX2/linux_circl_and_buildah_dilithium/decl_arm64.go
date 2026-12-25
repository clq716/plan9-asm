package dilithium

// mulBy2toDNEON sets p[i] = q[i] << 13 for all i, without reduction. Bits
// shifted out are lost, so the product is exact only for q[i] < 2^19. p may be
// equal to q; other overlaps are not allowed.
//
//go:noescape
func mulBy2toDNEON(p *[256]uint32, q *[256]uint32)
