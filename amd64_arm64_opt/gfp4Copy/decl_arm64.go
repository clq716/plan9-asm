package bn256

type gfP [4]uint64

type gfP2 struct{ x, y gfP }

type gfP4 struct{ x, y gfP2 }

//go:noescape
func gfp4Copy(res, in *gfP4)
