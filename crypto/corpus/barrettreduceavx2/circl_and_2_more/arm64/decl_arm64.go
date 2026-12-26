package common

// barrettReduceNEON replaces every coefficient x by x - floor(20159x / 2^26) q,
// q = 3329. The result is in [0, q] and congruent to x; it is q, not 0, for the
// negative multiples of q. Every input value is valid.
//
//go:noescape
func barrettReduceNEON(p *[256]int16)
