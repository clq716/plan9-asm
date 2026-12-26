package runtime

import "unsafe"

//go:noescape
func memclrNoHeapPointers(ptr unsafe.Pointer, n uintptr)
