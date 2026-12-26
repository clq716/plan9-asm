//go:build plan9_record

package delta

import "plan9asm/internal/golden"

// Declared in the original's test files.

var rotateLeft32 = [8]uint32{7, 0, 1, 2, 3, 4, 5, 6}

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: validatePrefixAndSuffixLengthValuesAVX2},
}
