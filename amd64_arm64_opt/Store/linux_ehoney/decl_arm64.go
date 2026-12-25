package atomic

//go:noescape
func Store(ptr *uint32, val uint32)
