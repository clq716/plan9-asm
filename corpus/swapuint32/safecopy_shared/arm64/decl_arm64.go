package safecopy

import "unsafe"

//go:noescape
func swapUint32(ptr unsafe.Pointer, new uint32) (old uint32, sig int32)
