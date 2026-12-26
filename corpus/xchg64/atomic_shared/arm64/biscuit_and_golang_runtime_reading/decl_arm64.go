package atomic

//go:noescape
func Xchg64(ptr *uint64, new uint64) uint64
