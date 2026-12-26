package highwayhash

import (
	"plan9asm/arm64/initialize/linux_highwayhash/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: initialize},
}

func init() { portOther["asm:other"] = upstream.InitializeNEON }
