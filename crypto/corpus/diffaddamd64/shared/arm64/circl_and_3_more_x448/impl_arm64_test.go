package x448

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "sve", Need: "sve", Fn: diffAdd},
	{Name: "scalar", Fn: diffAddScalar},
}
