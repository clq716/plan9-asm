//go:build plan9_record

package xxhash3

import (
	"unsafe"

	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "sse2", Fn: accumSSE2},
	{Name: "avx2", Need: "avx2", Fn: accumAVX2},
}

// portOther is an existing arm64 kernel.
var portOther func(acc *[8]uint64, data, key unsafe.Pointer, len uint64)
