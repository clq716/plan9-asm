package checksum

import (
	"plan9asm/corpus/checksumavx2/nebula_checksum/arm64/upstream"
	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: checksumNEON},
}

func init() { portOther["asm:other"] = upstream.Checksum }
