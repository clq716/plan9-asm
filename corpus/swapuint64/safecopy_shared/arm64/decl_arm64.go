package safecopy

import "unsafe"

//go:noescape
func swapUint64(ptr unsafe.Pointer, new uint64) (old uint64, sig int32)
