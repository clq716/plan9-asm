package s2

//go:noescape
func emitCopy(dst []byte, offset int, length int) int
