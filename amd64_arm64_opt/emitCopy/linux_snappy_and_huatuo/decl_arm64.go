package snappy

//go:noescape
func emitCopy(dst []byte, offset, length int) int
