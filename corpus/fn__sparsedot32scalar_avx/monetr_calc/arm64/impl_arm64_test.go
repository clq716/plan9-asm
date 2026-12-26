package calc

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "sve", Need: "sve", Fn: __sparseDot32ScalarSVE}}
