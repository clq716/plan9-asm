package bn256

type gfP [4]uint64

type gfP2 struct{ x, y gfP }

type gfP6 struct{ x, y, z gfP2 }

//go:noescape
func gfp6Copy(res, in *gfP6)
