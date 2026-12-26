package mem

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "neon", Need: "asimd", Fn: indexPair32}}
