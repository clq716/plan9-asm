package qsort

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "avx", Need: "avx", Fn: insertionsort128NoSwap}}
