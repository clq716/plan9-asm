package casetransform

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "asimd sve", Fn: BytesToLowerASCII}}
