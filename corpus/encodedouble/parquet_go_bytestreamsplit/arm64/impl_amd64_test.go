//go:build plan9_record

package bytestreamsplit

import "plan9asm/internal/golden"

// The original declares this switch in its test files.
var encodeDoubleHasAVX512 bool

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Enable: func() { encodeDoubleHasAVX512 = false }, Fn: encodeDouble},
	{Name: "avx512", Need: "avx512f avx512dq avx512bw avx512vbmi", Enable: func() { encodeDoubleHasAVX512 = true }, Fn: encodeDouble},
}
