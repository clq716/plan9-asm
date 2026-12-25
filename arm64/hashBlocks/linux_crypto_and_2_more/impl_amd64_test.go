package blake2s

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "sse2", Fn: hashBlocksSSE2},
	{Name: "sse4", Fn: hashBlocksSSE4},
	{Name: "ssse3", Fn: hashBlocksSSSE3},
}
