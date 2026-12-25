package matfuncs

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx", Need: "avx", Fn: AddAVX64},
	{Name: "sse", Fn: AddSSE64},
}
