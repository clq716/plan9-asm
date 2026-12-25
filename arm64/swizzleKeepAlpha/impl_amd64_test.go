package pixelconv

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: swizzleKeepAlphaAVX2},
	{Name: "ssse3", Need: "ssse3", Fn: swizzleKeepAlphaSSSE3},
}
