package nistec

type p256Element [4]uint64

//go:noescape
func p256NegCond(val *p256Element, cond int)
