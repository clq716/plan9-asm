package syswr

import "unsafe"

func mincore(addr unsafe.Pointer, n uintptr, dst *byte) int32
