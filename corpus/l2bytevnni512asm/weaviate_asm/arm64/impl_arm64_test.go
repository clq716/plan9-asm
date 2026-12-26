package asm

import (
	"plan9asm/internal/golden"
	"plan9asm/corpus/l2bytevnni512asm/weaviate_asm/arm64/upstream"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve asimddp", Fn: l2ByteSVEAsm}}

func init() { portOther = upstream.Dot }
