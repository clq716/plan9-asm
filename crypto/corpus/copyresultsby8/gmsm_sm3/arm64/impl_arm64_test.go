package sm3

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "neon", Need: "asimd", Fn: copyResultsBy8}}
