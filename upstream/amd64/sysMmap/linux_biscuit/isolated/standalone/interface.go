//go:build linux && amd64

package target

import "unsafe"

//go:noescape
func sysMmap(addr unsafe.Pointer, n uintptr, prot, flags, fd int32, off uint32) (p unsafe.Pointer, err int)
