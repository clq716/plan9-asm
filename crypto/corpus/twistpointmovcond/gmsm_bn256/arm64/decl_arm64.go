package bn256

type gfP [4]uint64

type gfP2 struct{ x, y gfP }

type twistPoint struct{ x, y, z, t gfP2 }

//go:noescape
func twistPointMovCond(res, a, b *twistPoint, cond int)
