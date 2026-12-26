package target

import "unsafe"

//go:noescape
func sysMunmap(addr unsafe.Pointer, n uintptr)
