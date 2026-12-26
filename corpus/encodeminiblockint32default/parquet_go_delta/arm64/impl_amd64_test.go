//go:build plan9_record

package delta

import "plan9asm/internal/golden"

// Declared only in the original's test files.
const miniBlockSize = 32

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: encodeMiniBlockInt32Default},
}
