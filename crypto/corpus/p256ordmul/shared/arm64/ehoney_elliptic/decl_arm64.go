package elliptic

//go:noescape
func p256OrdMul(res, in1, in2 []uint64)
