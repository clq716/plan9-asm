package syswr

import "unsafe"

//go:noescape
func write1(fd uintptr, p unsafe.Pointer, n int32) int32
