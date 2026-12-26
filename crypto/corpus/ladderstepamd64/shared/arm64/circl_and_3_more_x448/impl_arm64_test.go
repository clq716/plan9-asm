package x448

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "sve", Need: "sve", Fn: ladderStep},
	{Name: "scalar", Fn: ladderStepScalar},
}
