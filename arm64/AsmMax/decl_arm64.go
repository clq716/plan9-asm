package min

// AsmMax returns the larger of a and b (signed).
//
//go:noescape
func AsmMax(a, b int) int
