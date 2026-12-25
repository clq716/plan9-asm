package atomic

//go:noescape
func Store64(ptr *uint64, val uint64)
