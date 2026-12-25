package tschecksum

import (
	"plan9asm/arm64/Checksum/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: checksumNEON},
}

func init() { portOther["asm:other"] = upstream.Checksum }
