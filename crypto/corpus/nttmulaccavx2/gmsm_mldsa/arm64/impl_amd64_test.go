//go:build plan9_record

package mldsa

import "plan9asm/crypto/internal/golden"

// Declared in the original's test files.

type fieldElement uint32

type nttElement [256]fieldElement

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: nttMulAccAVX2},
}
