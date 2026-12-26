package bn256

type gfP [4]uint64

type gfP2 struct{ x, y gfP }

type gfP4 struct{ x, y gfP2 }

type gfP12 struct{ x, y, z gfP4 }

//go:noescape
func gfP12MovCond(res, a, b *gfP12, cond int)
