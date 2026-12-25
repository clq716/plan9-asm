package embeddings

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "neon", Need: "asimddp", Fn: dotNEON}}
