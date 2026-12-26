package elliptic

import (
	"plan9asm/arm64/internal/golden"
	"plan9asm/arm64/p256Mul/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: p256Mul},
}

func init() { portUpstream = upstream.P256Mul }
