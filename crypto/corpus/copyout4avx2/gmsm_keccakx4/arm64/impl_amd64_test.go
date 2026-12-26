//go:build plan9_record

package keccakx4

import "plan9asm/crypto/internal/golden"

// Declared in the original's test files.

type State4 [100]uint64

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: copyOut4AVX2},
}
