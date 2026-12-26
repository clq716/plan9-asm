package common

// normalizeNEON replaces every coefficient by its residue modulo q = 3329 in [0, q).
// Every input value is valid.
//
//go:noescape
func normalizeNEON(p *[256]int16)
