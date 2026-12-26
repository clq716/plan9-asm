//go:build plan9_record

package runtime

import "plan9asm/internal/golden"

// Declared in the original's test files.

type Resobjs_t [24]uint32

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: Objscmp},
}
