package keccakx4

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Need: "sha3", Fn: permute4NEON},
}
