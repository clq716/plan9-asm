package xor

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: matrixAVX2small},
	{Name: "sse2", Fn: matrixSSE2small},
}
