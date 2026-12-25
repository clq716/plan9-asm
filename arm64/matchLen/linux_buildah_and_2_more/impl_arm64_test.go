package zstd

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "sve", Need: "sve", Fn: matchLen},
	{Name: "kernel", Need: "sve", Fn: matchLenSVE},
}
