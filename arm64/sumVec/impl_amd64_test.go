package mamabear

import "plan9asm/arm64/internal/golden"

// Declared in the original's test files.

type Element [1]uint64

var impls = []golden.Impl[portFn]{
	{Name: "avx512", Need: "avx512f", Fn: sumVec},
}
