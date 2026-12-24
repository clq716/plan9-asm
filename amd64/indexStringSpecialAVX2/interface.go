package decoder

import "unsafe"

//go:noescape
func indexStringSpecialAVX2(p unsafe.Pointer, n int) (index int, high uint64)
