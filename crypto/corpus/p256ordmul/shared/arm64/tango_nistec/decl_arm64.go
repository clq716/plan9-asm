package nistec

type p256OrdElement [4]uint64

//go:noescape
func p256OrdMul(res, in1, in2 *p256OrdElement)
