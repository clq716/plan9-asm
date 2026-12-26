package dilithium

// subNEON sets p[i] = a[i] + (2q - b[i]) modulo 2^32 for all i, q = 8380417,
// without any reduction. The result is a - b modulo q only if b[i] <= 2q and
// a[i]+2q-b[i] < 2^32, but the formula holds for every input. p may be equal to
// a, b or both; other overlaps are not allowed.
//
//go:noescape
func subNEON(p *[256]uint32, a *[256]uint32, b *[256]uint32)
