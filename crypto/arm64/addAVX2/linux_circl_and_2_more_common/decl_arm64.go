package common

// addNEON sets p[i] = a[i] + b[i] modulo 2^16 for all i, without any reduction
// modulo q. Every input value is valid. p may overlap a and b if it starts at or
// before them. Any other overlap may give wrong results.
//
//go:noescape
func addNEON(p *[256]int16, a *[256]int16, b *[256]int16)
