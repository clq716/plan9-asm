//go:build plan9_record

package simdjson

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: find_whitespace_and_structurals},
	{Name: "avx512", Need: "avx512f avx512bw", Fn: find_whitespace_and_structurals_avx512},
}
