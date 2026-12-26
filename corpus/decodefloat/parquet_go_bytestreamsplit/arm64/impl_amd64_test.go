//go:build plan9_record

package bytestreamsplit

import "plan9asm/internal/golden"

// The original declares this switch in its test files.
var decodeFloatHasAVX2 bool

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Enable: func() { decodeFloatHasAVX2 = false }, Fn: decodeFloat},
	{Name: "avx2", Need: "avx2", Enable: func() { decodeFloatHasAVX2 = true }, Fn: decodeFloat},
}
