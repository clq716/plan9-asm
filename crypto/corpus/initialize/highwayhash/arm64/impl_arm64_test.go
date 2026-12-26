package highwayhash

import (
	"plan9asm/crypto/corpus/initialize/highwayhash/arm64/upstream"
	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: initialize},
}

func init() { portOther["asm:other"] = upstream.InitializeNEON }
