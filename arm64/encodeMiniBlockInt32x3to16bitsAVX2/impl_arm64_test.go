package delta

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Need: "asimd", Fn: encodeMiniBlockInt32x3to16bitsNEON},
}
