package asm

import (
	"plan9asm/arm64/DotNibbleNibble/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve asimddp", Fn: dotNibbleNibbleSVEAsm}}

func init() { portOther = upstream.Dot }
