package xxhash

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: Sum64},
}

// portOther is an existing arm64 kernel.
var portOther portFn
