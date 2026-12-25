package asm

import (
	"plan9asm/arm64/internal/golden"
	"plan9asm/arm64/l2ByteVNNI512Asm/upstream"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve asimddp", Fn: l2ByteSVEAsm}}

func init() { portOther = upstream.Dot }
