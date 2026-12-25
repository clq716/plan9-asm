package rtmemmove

import "unsafe"

//go:noescape
func memmove(to, from unsafe.Pointer, n uintptr)
