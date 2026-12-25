package simdjson

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "sve", Need: "sve", Fn: flatten_bits_incremental},
}

var sliceImpls = []golden.Impl[portSliceFn]{
	{Name: "neon+sve", Need: "sve pmull", Fn: find_structural_bits_in_slice},
}
