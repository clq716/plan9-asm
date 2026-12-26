//go:build amd64 || arm64

package atomic

import "unsafe"

// Copy of the declaration next to the assembly slice; the symbol is bound to
// this package by entry_amd64.s / entry_arm64.s.
func Casp1(ptr *unsafe.Pointer, old, new unsafe.Pointer) bool
