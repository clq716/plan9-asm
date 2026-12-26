package biwrite

import "unsafe"

//go:noescape
func write(fd uintptr, p unsafe.Pointer, n int32) int32
