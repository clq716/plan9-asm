package nistec

type P256Point [96]byte

//go:noescape
func p256MovCond(res, a, b *P256Point, cond int)
