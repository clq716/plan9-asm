package rle

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Need: "avx2", Fn: encodeInt32Bitpack1to16bitsAVX2},
}
