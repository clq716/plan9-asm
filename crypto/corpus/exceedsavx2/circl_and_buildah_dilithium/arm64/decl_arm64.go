package dilithium

// exceedsNEON returns 1 if min(p[i], q-p[i]) >= bound for any i, q = 8380417,
// else 0. The coefficients must be at most q, as after Normalize and the Unpack
// functions of circl; every bound is valid. A larger coefficient may count as
// within the bound, where the amd64 and the portable version return 1. All
// coefficients are always read, so the time does not depend on them.
//
//go:noescape
func exceedsNEON(p *[256]uint32, bound uint32) uint8
