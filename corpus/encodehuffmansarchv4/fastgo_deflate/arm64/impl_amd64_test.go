//go:build plan9_record

package deflate

import "plan9asm/internal/golden"

// Declared in the original's test files.

type histogram struct {
	distanceCodes [31]uint32
	literalCodes  [256 + 1 + (258 - 3 + 1)]uint32 // lit[0,255] | eob[256] | len[3,258]
}

type BitBuf struct {
	output []byte
	idx    int
	bits   uint64
	bitLen int
}

var impls = []golden.Impl[portFn]{
	{Name: "avx512", Need: "avx512f avx512bw avx512dq avx512vl", Fn: encodeHuffmansArchV4},
}
