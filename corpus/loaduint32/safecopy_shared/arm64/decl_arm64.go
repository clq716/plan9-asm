package safecopy

import "unsafe"

//go:noescape
func loadUint32(ptr unsafe.Pointer) (val uint32, sig int32)
