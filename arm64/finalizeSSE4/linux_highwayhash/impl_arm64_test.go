package highwayhash

import (
	"plan9asm/arm64/finalizeSSE4/linux_highwayhash/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: finalizeNEON},
}

func init() { portOther["asm:other"] = upstream.FinalizeNEON }
