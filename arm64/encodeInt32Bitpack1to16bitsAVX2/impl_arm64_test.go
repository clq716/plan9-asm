package rle

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Need: "asimd", Fn: encodeInt32Bitpack1to16bitsNEON},
}
