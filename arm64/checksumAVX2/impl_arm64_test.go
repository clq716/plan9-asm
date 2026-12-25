package checksum

import (
	"plan9asm/arm64/checksumAVX2/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: checksumNEON},
}

func init() { portOther["asm:other"] = upstream.Checksum }
