//go:build plan9_record

package fourq

import "plan9asm/crypto/internal/golden"

// Declared in the original's test files.

type Fq [32]byte

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: fqCmov},
}
