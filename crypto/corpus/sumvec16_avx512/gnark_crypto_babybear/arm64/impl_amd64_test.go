//go:build plan9_record

package babybear

import "plan9asm/crypto/internal/golden"

// Declared in the original's test files.

type Element [16]uint32

var impls = []golden.Impl[portFn]{
	{Name: "avx512", Need: "avx512f avx512dq", Fn: sumVec16_AVX512},
}
