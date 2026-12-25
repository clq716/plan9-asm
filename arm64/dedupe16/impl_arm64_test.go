package sortedset

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "neon", Fn: dedupe16}}
