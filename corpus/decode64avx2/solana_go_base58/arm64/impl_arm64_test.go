package base58

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Need: "asimddp", Fn: decode64NEON},
}
