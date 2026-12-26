//go:build plan9_record

package xxh3

import "plan9asm/internal/golden"

// Declared in the original's test files.

type u64 = uint64

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: accumBlockAVX2},
	{Name: "avx512", Need: "avx512f avx512vl", Fn: accumBlockAVX512},
	{Name: "sse2", Fn: accumBlockSSE},
}

// portOther is the existing arm64 kernel.
var portOther portFn
