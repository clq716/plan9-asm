package mem

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "asimd sve", Fn: countPair1}}
