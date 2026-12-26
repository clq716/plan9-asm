package qsort

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: insertionsort128NoSwap}}
