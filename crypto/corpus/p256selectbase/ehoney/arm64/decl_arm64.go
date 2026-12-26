package elliptic

//go:noescape
func p256SelectBase(point, table []uint64, idx int)
