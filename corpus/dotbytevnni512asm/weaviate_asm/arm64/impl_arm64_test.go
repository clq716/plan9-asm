package asm

import (
	"plan9asm/corpus/dotbytevnni512asm/weaviate_asm/arm64/upstream"
	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve asimddp", Fn: dotByteSVEAsm}}

func init() { portOther = upstream.Dot }
