package compression

import (
	"plan9asm/arm64/fwht64AVX/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: fwht64NEON},
}

var portOther portFn = upstream.FWHT
