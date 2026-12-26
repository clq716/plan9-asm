package asm

import (
	"plan9asm/corpus/dotbytenibble/weaviate_asm/arm64/upstream"
	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve asimddp", Fn: dotByteNibbleSVEAsm}}

func init() { portOther = upstream.Dot }
