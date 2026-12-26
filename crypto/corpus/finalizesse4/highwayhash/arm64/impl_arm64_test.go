package highwayhash

import (
	"plan9asm/crypto/corpus/finalizesse4/highwayhash/arm64/upstream"
	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: finalizeNEON},
}

func init() { portOther["asm:other"] = upstream.FinalizeNEON }
