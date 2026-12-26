//go:build plan9_record

package bytealg

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Enable: func() { hasAVX2, hasAVX512Count = false, false }, Fn: Count},
	{Name: "avx2", Need: "avx2", Enable: func() { hasAVX2, hasAVX512Count = true, false }, Fn: Count},
	{Name: "avx512", Need: "avx2 avx512f avx512vl avx512bw avx512dq", Enable: func() { hasAVX2, hasAVX512Count = true, true }, Fn: Count},
}
