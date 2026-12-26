package bn256

type gfP [4]uint64

//go:noescape
func gfpCopy(res, in *gfP)
