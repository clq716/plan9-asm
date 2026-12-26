package elliptic

import (
	"plan9asm/crypto/internal/golden"
	"plan9asm/crypto/corpus/p256selectbase/elliptic_shared/arm64/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: p256SelectBase},
}

func init() { portUpstream = upstream.P256SelectBase }
