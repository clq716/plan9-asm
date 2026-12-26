package s2

//go:noescape
func emitCopyNoRepeat(dst []byte, offset int, length int) int
