package csidh

import "plan9asm/arm64/internal/golden"

// Declared in the original's test files.

type fp [8]uint64

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: cswap512Amd64},
}
