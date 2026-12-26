package zstd

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "sve", Need: "sve", Fn: matchLen},
	{Name: "kernel", Need: "sve", Fn: matchLenSVE},
}
