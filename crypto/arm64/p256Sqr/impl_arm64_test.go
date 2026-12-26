package elliptic

import (
	"plan9asm/arm64/internal/golden"
	"plan9asm/arm64/p256Sqr/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: p256Sqr},
}

func init() { portUpstream = func(res, in []uint64) { upstream.P256Sqr(res, in, 1) } }
