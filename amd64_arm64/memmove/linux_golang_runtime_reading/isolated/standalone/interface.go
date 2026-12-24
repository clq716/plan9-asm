package rtmemmove

import "unsafe"

//go:noescape
func memmove(to, from unsafe.Pointer, n uintptr)

// useAVXmemmove and support_erms mirror the runtime feature switches read by
// the amd64 memmove body; tests toggle them to exercise every code path.
var (
	useAVXmemmove byte
	support_erms  byte
)
