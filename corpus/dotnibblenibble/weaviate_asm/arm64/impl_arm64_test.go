package asm

import (
	"plan9asm/corpus/dotnibblenibble/weaviate_asm/arm64/upstream"
	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve asimddp", Fn: dotNibbleNibbleSVEAsm}}

func init() { portOther = upstream.Dot }
