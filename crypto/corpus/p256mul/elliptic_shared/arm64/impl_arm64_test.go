package elliptic

import (
	"plan9asm/crypto/internal/golden"
	"plan9asm/crypto/corpus/p256mul/elliptic_shared/arm64/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: p256Mul},
}

func init() { portUpstream = upstream.P256Mul }
