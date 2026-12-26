package sm3

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "neon", Need: "asimd", Fn: transposeMatrix8x8}}
