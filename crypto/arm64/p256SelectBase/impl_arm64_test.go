package elliptic

import (
	"plan9asm/arm64/internal/golden"
	"plan9asm/arm64/p256SelectBase/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: p256SelectBase},
}

func init() { portUpstream = upstream.P256SelectBase }
