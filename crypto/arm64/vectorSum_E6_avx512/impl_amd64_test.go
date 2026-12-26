package extensions

import "plan9asm/arm64/internal/golden"

// Declared in the original's test files.

type E6 [6]uint32

var impls = []golden.Impl[portFn]{
	{Name: "avx512", Need: "avx512f", Fn: vectorSum_E6_avx512},
}
