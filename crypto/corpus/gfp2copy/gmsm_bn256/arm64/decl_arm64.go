package bn256

type gfP [4]uint64

type gfP2 struct{ x, y gfP }

//go:noescape
func gfp2Copy(res, in *gfP2)
