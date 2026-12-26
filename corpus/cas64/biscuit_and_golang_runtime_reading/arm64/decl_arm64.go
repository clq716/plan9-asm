package atomic

//go:noescape
func Cas64(ptr *uint64, old, new uint64) bool
