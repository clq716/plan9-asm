package common

// tangleNEON changes the order of the coefficients from the normal one to the one
// that nttNEON, invNttNEON and mulHatNEON use: in every group of 64, coefficient
// 4c + r (c < 16, r < 4) moves to position 16r + c. detangleNEON is the inverse.
//
//go:noescape
func tangleNEON(p *[256]int16)
