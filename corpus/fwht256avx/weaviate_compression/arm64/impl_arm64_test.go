package compression

import (
	"plan9asm/corpus/fwht256avx/weaviate_compression/arm64/upstream"
	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: fwht256NEON},
}

var portOther portFn = upstream.FWHT
