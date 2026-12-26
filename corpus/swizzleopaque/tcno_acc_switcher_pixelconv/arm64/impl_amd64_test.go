//go:build plan9_record

package pixelconv

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: swizzleOpaqueAVX2},
	{Name: "avx2nt", Need: "avx2", Fn: swizzleOpaqueAVX2NT},
	{Name: "ssse3", Need: "ssse3", Fn: swizzleOpaqueSSSE3},
}
