//go:build plan9_record

package xxhash

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: Sum64},
}

// portOther is an existing arm64 kernel.
var portOther portFn
