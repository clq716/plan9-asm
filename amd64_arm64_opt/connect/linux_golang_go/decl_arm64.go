package syswr

import "unsafe"

func connect(fd int32, addr unsafe.Pointer, len int32) int32
