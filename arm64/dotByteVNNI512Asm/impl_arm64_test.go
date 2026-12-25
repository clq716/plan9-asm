package asm

import (
	"plan9asm/arm64/dotByteVNNI512Asm/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve asimddp", Fn: dotByteSVEAsm}}

func init() { portOther = upstream.Dot }
