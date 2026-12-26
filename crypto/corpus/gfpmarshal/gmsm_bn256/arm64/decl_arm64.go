package bn256

type gfP [4]uint64

//go:noescape
func gfpMarshal(out *[32]byte, in *gfP)
