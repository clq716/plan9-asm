package sm2ec

type SM2P256Point [96]byte

//go:noescape
func p256MovCond(res, a, b *SM2P256Point, cond int)
