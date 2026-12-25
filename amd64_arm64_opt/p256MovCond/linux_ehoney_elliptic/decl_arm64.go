package elliptic

//go:noescape
func p256MovCond(res, a, b []uint64, cond int)
