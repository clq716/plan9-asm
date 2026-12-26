package simdjson

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: find_whitespace_and_structurals},
}
