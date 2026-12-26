//go:build plan9_record

package deflate

import "plan9asm/internal/golden"

// Declared in the original's test files.

type histogram struct {
	distanceCodes [31]uint32
	literalCodes  [513]uint32
}

type token uint32

type BitBuf struct {
	output []byte
	idx    int
	bits   uint64
	bitLen int
}

var impls = []golden.Impl[portFn]{
	{Name: "avx512", Need: "avx512f avx512bw avx512dq bmi2", Fn: encodeTokensArchV4},
}
