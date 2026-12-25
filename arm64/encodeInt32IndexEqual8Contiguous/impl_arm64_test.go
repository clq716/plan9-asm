package rle

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: encodeInt32IndexEqual8ContiguousNEON},
}
