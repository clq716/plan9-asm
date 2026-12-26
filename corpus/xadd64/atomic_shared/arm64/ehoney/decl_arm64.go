package atomic

//go:noescape
func Xadd64(ptr *uint64, delta int64) uint64
