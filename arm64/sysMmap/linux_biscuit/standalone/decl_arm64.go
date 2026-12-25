//go:build linux

package target

import "unsafe"

// hackmode diverts sysMmap to hack_mmap when it is not zero. Both stand in for
// the variable and the function of the biscuit kernel.
var hackmode uintptr

func hack_mmap() {}

// sysMmap calls Linux mmap and returns (address, 0) or (nil, errno). off is an
// unsigned byte offset and must be a multiple of the page size, which can be
// larger than 4096 on arm64. The scheduler is not told about the system call.
// While hackmode is not zero no system call is made and the results are not set.
//
//go:noescape
func sysMmap(addr unsafe.Pointer, n uintptr, prot, flags, fd int32, off uint32) (p unsafe.Pointer, err int)
