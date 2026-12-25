package swizzle

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "ssse3", Need: "ssse3", Fn: bgra16},
}
