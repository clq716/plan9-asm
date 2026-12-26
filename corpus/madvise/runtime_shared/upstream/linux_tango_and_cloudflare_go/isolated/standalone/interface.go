package target

import "unsafe"

//go:noescape
func madvise(addr unsafe.Pointer, n uintptr, flags int32) int32
