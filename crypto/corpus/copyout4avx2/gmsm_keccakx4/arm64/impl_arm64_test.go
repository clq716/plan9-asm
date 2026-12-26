package keccakx4

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: copyOut4NEON},
}
