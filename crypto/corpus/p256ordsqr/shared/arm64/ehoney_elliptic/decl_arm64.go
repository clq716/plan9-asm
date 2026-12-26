package elliptic

//go:noescape
func p256OrdSqr(res, in []uint64, n int)
