package common

// detangleNEON is the inverse of tangleNEON: in every group of 64, the coefficient
// at position 16r + c (r < 4, c < 16) moves to its normal position 4c + r.
//
//go:noescape
func detangleNEON(p *[256]int16)
