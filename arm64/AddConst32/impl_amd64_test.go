package matfuncs

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx", Need: "avx", Fn: AddConstAVX32},
	{Name: "sse", Fn: AddConstSSE32},
}
