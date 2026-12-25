package xxh3

import (
	"plan9asm/arm64/accumBlock/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: accumBlockNEON},
}

// portOther is the existing arm64 kernel.
var portOther portFn = upstream.AccumBlockNEON
