package add

// AsmAdd returns a+b modulo 2^64.
//
//go:noescape
func AsmAdd(a, b int) int
