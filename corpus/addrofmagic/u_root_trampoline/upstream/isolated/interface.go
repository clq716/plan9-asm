//go:build linux && amd64 && !tinygo

// Package trampoline: copy of the declaration that sits next to the assembly
// slice (see ../interface.go); the assembly is included by entry_amd64.s.
package trampoline

func addrOfMagic() uintptr
