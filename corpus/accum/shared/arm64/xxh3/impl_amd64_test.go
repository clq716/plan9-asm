//go:build plan9_record

package xxh3

import (
	"unsafe"

	"plan9asm/internal/golden"
)

// The original declares u64 in its own test file, which is not part of this build.
type u64 = uint64

var impls = []golden.Impl[portFn]{
	{Name: "sse2", Fn: accumSSE},
	{Name: "avx2", Need: "avx2", Fn: accumAVX2},
	{Name: "avx512", Need: "avx512f avx512vl", Fn: accumAVX512},
}

// portOther is the existing arm64 kernel.
var portOther func(acc *[8]u64, data, key unsafe.Pointer, len u64)
