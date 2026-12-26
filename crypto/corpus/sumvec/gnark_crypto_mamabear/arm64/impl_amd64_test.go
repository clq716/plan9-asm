//go:build plan9_record

package mamabear

import "plan9asm/crypto/internal/golden"

// Declared in the original's test files.

type Element [1]uint64

var impls = []golden.Impl[portFn]{
	{Name: "avx512", Need: "avx512f", Fn: sumVec},
}
