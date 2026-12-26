//go:build plan9_record

package sm3

import "plan9asm/crypto/internal/golden"

// Declared in the original's test files.

type digest struct {
	h   [8]uint32
	x   [64]byte
	nx  int
	len uint64
}

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: blockSIMD},
}
