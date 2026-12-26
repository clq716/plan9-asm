//go:build plan9_record

package bytestreamsplit

import "plan9asm/internal/golden"

// The original declares this switch in its test files.
var encodeFloatHasAVX512 bool

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Enable: func() { encodeFloatHasAVX512 = false }, Fn: encodeFloat},
	{Name: "avx512", Need: "avx2 avx512f avx512vl avx512bw", Enable: func() { encodeFloatHasAVX512 = true }, Fn: encodeFloat},
}
