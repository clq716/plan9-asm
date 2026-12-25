package common

// subNEON sets p[i] = a[i] - b[i] modulo 2^16 for all i, without any reduction
// modulo q. Every input value is valid. p may be equal to a, b or both; other
// overlaps are not allowed.
//
//go:noescape
func subNEON(p *[256]int16, a *[256]int16, b *[256]int16)
