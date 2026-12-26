package min

// AsmMin returns the smaller of a and b (signed).
//
//go:noescape
func AsmMin(a, b int) int
