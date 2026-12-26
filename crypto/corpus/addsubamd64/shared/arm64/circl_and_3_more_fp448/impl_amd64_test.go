//go:build plan9_record

package fp448

import "plan9asm/crypto/internal/golden"

// Declared in the original's test file.
type Elt [56]byte

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: addsubAmd64},
}
