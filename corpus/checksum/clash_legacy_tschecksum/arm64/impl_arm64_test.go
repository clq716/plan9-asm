package tschecksum

import (
	"plan9asm/corpus/checksum/clash_legacy_tschecksum/arm64/upstream"
	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: checksumNEON},
}

func init() { portOther["asm:other"] = upstream.Checksum }
