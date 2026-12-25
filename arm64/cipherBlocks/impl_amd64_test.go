package ws

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: cipherBlocksAVX2},
	{Name: "sse2", Fn: cipherBlocksSSE2},
}

var portOther portFn
