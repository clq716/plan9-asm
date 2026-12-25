package simdjson

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "default", Need: "bmi1", Fn: _finalize_structurals},
	{Name: "avx512", Need: "avx512f avx512bw bmi1", Fn: _finalize_structurals_avx512},
}
