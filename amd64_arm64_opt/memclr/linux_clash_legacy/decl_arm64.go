package safecopy

//go:noescape
func memclr(ptr uintptr, n uintptr) (fault uintptr, sig int32)
