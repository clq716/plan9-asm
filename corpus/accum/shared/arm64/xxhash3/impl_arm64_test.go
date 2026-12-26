package xxhash3

import (
	"plan9asm/corpus/accum/shared/arm64/xxhash3/upstream"
	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: accumNEON},
}

// portOther is the existing arm64 kernel.
var portOther = upstream.AccumNEON
