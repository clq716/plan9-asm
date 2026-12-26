package safecopy

// useZVA is true if DC ZVA is allowed and zeroes 64-byte blocks.
var useZVA bool

//go:noescape
func memclr(ptr uintptr, n uintptr, fast bool) (fault uintptr, sig int32)
