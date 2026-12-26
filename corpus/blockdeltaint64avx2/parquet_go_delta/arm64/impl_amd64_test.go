//go:build plan9_record

package delta

import "plan9asm/internal/golden"

// Declared in the original's test files.

const blockSize = 128

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: blockDeltaInt64AVX2},
}
