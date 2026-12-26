package jsonstring

import "unsafe"

//go:noescape
func scanStringAVX2(p unsafe.Pointer, n int, tables *nibbleTables) int
