package runtime

import "unsafe"

func getrlimit(kind int32, limit unsafe.Pointer) int32
