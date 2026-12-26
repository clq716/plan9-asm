package pixelconv

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: swizzleKeepAlphaNEON},
}
