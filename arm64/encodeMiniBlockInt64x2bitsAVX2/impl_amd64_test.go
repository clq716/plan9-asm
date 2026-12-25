package delta

import "plan9asm/arm64/internal/golden"

// Declared only in the original's test files.
const miniBlockSize = 32

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Need: "avx2 bmi2", Fn: encodeMiniBlockInt64x2bitsAVX2},
}
