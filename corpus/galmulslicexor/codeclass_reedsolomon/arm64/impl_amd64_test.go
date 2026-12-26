//go:build plan9_record

package reedsolomon

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: galMulAVX2Xor},
	{Name: "ssse3", Need: "ssse3", Fn: galMulSSSE3Xor},
}
