package matfuncs

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx", Need: "avx", Fn: MulConstAVX32},
	{Name: "sse", Fn: MulConstSSE32},
}
