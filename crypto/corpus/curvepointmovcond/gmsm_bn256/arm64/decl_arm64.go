package bn256

type gfP [4]uint64

type curvePoint struct{ x, y, z, t gfP }

//go:noescape
func curvePointMovCond(res, a, b *curvePoint, cond int)
