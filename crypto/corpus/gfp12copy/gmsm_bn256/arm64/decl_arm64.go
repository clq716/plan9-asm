package bn256

type gfP [4]uint64

type gfP2 struct{ x, y gfP }

type gfP4 struct{ x, y gfP2 }

type gfP12 struct{ x, y, z gfP4 }

//go:noescape
func gfp12Copy(res, in *gfP12)
