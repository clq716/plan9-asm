package elliptic

//go:noescape
func p256Select(point, table []uint64, idx int)
