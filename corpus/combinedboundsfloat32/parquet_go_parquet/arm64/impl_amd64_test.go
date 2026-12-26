//go:build plan9_record

package parquet

import "plan9asm/internal/golden"

// The original declares this switch in its test file.
var hasAVX512VL bool

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Enable: func() { hasAVX512VL = false }, Fn: combinedBoundsFloat32},
	{Name: "avx512", Need: "avx512f avx512vl", Enable: func() { hasAVX512VL = true }, Fn: combinedBoundsFloat32},
}
