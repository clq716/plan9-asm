package xxhash3

import (
	"plan9asm/arm64/accum/xxhash3/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: accumNEON},
}

// portOther is the existing arm64 kernel.
var portOther = upstream.AccumNEON
