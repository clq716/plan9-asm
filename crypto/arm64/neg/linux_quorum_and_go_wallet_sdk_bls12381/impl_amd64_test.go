package bls12381

import "plan9asm/arm64/internal/golden"

// The original declares this type in its test files.
type fe [6]uint64

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: _neg},
}
