package x448

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "sve", Need: "sve", Fn: ladderStep},
	{Name: "scalar", Fn: ladderStepScalar},
}
