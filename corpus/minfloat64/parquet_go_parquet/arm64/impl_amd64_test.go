//go:build plan9_record

package parquet

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Enable: func() { hasAVX512VL = false }, Fn: minFloat64},
	{Name: "avx512", Need: "avx512f avx512vl", Enable: func() { hasAVX512VL = true }, Fn: minFloat64},
}
