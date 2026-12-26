//go:build plan9_record

package parquet

import "plan9asm/internal/golden"

// Declared in the original's test files.

var hasAVX512VL bool

type errno int

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Enable: func() { hasAVX512VL = false }, Fn: dictionaryBoundsFloat32},
	{Name: "avx512", Need: "avx512f avx512vl avx512bw avx512dq", Enable: func() { hasAVX512VL = true }, Fn: dictionaryBoundsFloat32},
}
