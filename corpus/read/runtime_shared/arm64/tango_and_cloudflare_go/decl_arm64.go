package runtime

import "unsafe"

func read(fd int32, p unsafe.Pointer, n int32) int32
