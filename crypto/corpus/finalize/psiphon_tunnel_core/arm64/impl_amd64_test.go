//go:build plan9_record

package siphash

import "plan9asm/crypto/internal/golden"

// Declared in the original's test files.

type digest struct {
	v0, v1, v2, v3 uint64
	k0, k1         uint64
	x              [8]byte
	nx             int
	size           int
	t              uint8
}

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: finalize},
}
