package ifelse

// AsmIf returns a if ok is true, otherwise b.
//
//go:noescape
func AsmIf(ok bool, a, b int) int
