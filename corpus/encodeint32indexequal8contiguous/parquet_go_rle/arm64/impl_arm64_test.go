package rle

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: encodeInt32IndexEqual8ContiguousNEON},
}
