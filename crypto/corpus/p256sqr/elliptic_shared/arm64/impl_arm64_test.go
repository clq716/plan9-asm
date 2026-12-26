package elliptic

import (
	"plan9asm/crypto/internal/golden"
	"plan9asm/crypto/corpus/p256sqr/elliptic_shared/arm64/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: p256Sqr},
}

func init() { portUpstream = func(res, in []uint64) { upstream.P256Sqr(res, in, 1) } }
