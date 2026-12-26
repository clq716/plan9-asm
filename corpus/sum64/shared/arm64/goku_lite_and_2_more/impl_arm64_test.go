package xxhash

import (
	"plan9asm/corpus/sum64/shared/arm64/goku_lite_and_2_more/upstream"
	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: Sum64},
}

// portOther is an existing arm64 kernel.
var portOther portFn = upstream.Sum64
