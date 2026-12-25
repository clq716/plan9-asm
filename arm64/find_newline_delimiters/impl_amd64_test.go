package simdjson

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2 bmi1", Fn: _find_newline_delimiters},
	{Name: "avx512", Need: "avx512f avx512bw bmi1", Fn: _find_newline_delimiters_avx512},
}
