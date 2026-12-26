package atomic

//go:noescape
func Xadd(ptr *uint32, delta int32) uint32
