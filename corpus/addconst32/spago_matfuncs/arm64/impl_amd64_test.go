//go:build plan9_record

package matfuncs

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx", Need: "avx", Fn: AddConstAVX32},
	{Name: "sse", Fn: AddConstSSE32},
}
