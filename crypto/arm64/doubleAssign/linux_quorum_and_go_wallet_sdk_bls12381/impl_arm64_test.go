package bls12381

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: doubleAssign},
}
