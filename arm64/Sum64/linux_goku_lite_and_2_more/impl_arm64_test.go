package xxhash

import (
	"plan9asm/arm64/Sum64/linux_goku_lite_and_2_more/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: Sum64},
}

// portOther is an existing arm64 kernel.
var portOther portFn = upstream.Sum64
