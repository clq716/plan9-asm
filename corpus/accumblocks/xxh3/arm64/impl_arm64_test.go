package xxh3

import (
	"plan9asm/corpus/accumblocks/xxh3/arm64/upstream"
	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: accumBlocksNEON},
}

// portOther is the existing arm64 kernel.
var portOther portFn = upstream.AccumBlocksNEON
