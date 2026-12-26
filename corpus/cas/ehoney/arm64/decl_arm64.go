package atomic

//go:noescape
func Cas(ptr *uint32, old, new uint32) bool
