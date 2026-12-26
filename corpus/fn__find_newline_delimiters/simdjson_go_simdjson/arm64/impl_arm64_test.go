package simdjson

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: _find_newline_delimiters},
}
