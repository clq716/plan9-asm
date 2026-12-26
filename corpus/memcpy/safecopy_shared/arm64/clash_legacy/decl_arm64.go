package safecopy

//go:noescape
func memcpy(dst, src uintptr, n uintptr) (fault uintptr, sig int32)
