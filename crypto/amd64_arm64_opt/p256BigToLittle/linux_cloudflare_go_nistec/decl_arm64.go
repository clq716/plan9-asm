package nistec

type p256Element [4]uint64

//go:noescape
func p256BigToLittle(res *p256Element, in *[32]byte)
