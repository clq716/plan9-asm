package delta

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Need: "asimd", Fn: encodeMiniBlockInt32x2bitsNEON},
}
