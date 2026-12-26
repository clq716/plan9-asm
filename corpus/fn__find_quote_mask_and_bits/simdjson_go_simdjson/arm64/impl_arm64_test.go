package simdjson

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Need: "pmull", Fn: find_quote_mask_and_bits},
}
