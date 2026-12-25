package asm

import (
	"plan9asm/arm64/DotByteNibble/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve asimddp", Fn: dotByteNibbleSVEAsm}}

func init() { portOther = upstream.Dot }
