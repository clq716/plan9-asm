//go:build linux

package target

import "unsafe"

// hackmode diverts sysMunmap to hack_munmap when it is not zero. Both stand in
// for the variable and the function of the biscuit kernel.
var hackmode uintptr

func hack_munmap() {}

// sysMunmap removes the mappings of the n bytes at addr with Linux munmap. addr
// must be a multiple of the page size, which can be larger than 4096 on arm64. If
// the kernel reports an error it stores to address 0xf1, which Go turns into a nil
// pointer panic. The scheduler is not told about the system call.
//
//go:noescape
func sysMunmap(addr unsafe.Pointer, n uintptr)
