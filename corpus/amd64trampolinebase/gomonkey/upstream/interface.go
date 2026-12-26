//go:build amd64
// +build amd64

package gomonkey

// amd64TrampolineBase returns the address of the metadata-safe assembly slots
// declared in trampoline_amd64.s.
func amd64TrampolineBase() uintptr
