package sm2ec

type p256Element [4]uint64

//go:noescape
func p256FromMont(res, in *p256Element)
