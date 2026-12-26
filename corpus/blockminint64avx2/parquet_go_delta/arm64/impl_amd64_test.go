//go:build plan9_record

package delta

import "plan9asm/internal/golden"

// The original declares this in its test file.
const blockSize = 128

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: blockMinInt64AVX2},
}
