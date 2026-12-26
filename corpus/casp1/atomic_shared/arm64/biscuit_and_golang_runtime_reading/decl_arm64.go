package atomic

import "unsafe"

func Casp1(ptr *unsafe.Pointer, old, new unsafe.Pointer) bool
