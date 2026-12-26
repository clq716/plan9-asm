package atomic

//go:noescape
func Xchg(ptr *uint32, new uint32) uint32
