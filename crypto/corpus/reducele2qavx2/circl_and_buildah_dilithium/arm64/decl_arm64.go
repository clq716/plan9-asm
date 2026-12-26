package dilithium

// reduceLe2QNEON replaces every x = p[i] by (x & 0x7fffff) + (x>>23)*8191,
// which is congruent to x modulo q = 8380417 and below 2q. Every input is
// valid. The value is not the smallest representative, and applying the
// function twice can change it again.
//
//go:noescape
func reduceLe2QNEON(p *[256]uint32)
