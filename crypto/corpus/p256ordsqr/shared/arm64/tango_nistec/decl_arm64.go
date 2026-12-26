package nistec

type p256OrdElement [4]uint64

//go:noescape
func p256OrdSqr(res, in *p256OrdElement, n int)
