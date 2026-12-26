//go:build plan9_record

package deflate

import "plan9asm/internal/golden"

// Declared in the original's test files.

type histogram struct {
	distanceCodes [31]uint32
	literalCodes  [513]uint32
}

type level2context struct {
	table       [1 << 15]uint16
	hist        histogram
	windowLevel int
}

type token uint32

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Need: "sse4_2 bmi2 avx512f avx512bw", Fn: lz77Asm32kL15V4},
}
