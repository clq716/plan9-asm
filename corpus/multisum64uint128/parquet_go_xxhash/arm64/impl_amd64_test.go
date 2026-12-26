//go:build plan9_record

package xxhash

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "generic", Enable: func() { hasAVX512 = false }, Fn: MultiSum64Uint128},
	{Name: "avx512", Need: "avx512f avx512dq", Enable: func() { hasAVX512 = true }, Fn: MultiSum64Uint128},
}
