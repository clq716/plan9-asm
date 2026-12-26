//go:build plan9_record

package csidh

import "plan9asm/crypto/internal/golden"

// Declared in the original's test files.

type fp [8]uint64

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: cswap512Amd64},
}
