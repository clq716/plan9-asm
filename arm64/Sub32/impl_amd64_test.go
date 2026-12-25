package matfuncs

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx", Need: "avx", Fn: SubAVX32},
	{Name: "sse", Fn: SubSSE32},
}
