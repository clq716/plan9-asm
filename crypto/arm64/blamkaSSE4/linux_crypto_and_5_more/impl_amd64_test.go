package argon2

import "plan9asm/arm64/internal/golden"

// Declared in the original's test files.
type block [128]uint64

var impls = []golden.Impl[portFn]{
	{Name: "ssse3", Need: "ssse3", Fn: blamkaSSE4},
}
