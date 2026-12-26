package compression

import (
	"plan9asm/corpus/fwht64avx/weaviate_compression/arm64/upstream"
	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: fwht64NEON},
}

var portOther portFn = upstream.FWHT
