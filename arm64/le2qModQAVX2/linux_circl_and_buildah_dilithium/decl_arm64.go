package dilithium

// le2qModQNEON reduces every p[i] from [0, 2q) to [0, q), q = 8380417. The
// coefficients must be below 2q. This is not checked: larger ones become p[i]-q, also from
// q+2^31 on, where the amd64 original and the Go version leave p[i] as it is.
//
//go:noescape
func le2qModQNEON(p *[256]uint32)
