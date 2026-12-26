//go:build plan9_record

package parquet

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Enable: func() { hasAVX512MinMaxBE128 = false }, Fn: minBE128},
	{Name: "avx512", Need: "avx512f avx512vl avx512bw avx512dq", Enable: func() { hasAVX512MinMaxBE128 = true }, Fn: minBE128},
}
