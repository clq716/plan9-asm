package compression

import (
	"plan9asm/arm64/fwht256AVX/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: fwht256NEON},
}

var portOther portFn = upstream.FWHT
