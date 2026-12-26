//go:build plan9_record

package bls12377

import "plan9asm/crypto/internal/golden"

// The original declares this type in its test files.
type fe [6]uint64

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: _neg},
}
