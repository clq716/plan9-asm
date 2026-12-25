package csidh

import "plan9asm/arm64/internal/golden"

// Declared in the original's test files.

var hasBMI2 bool

type fp [8]uint64

var impls = []golden.Impl[portFn]{
	{Name: "mulq", Enable: func() { hasBMI2 = false }, Fn: mul512Amd64},
	{Name: "mulx", Need: "bmi2", Enable: func() { hasBMI2 = true }, Fn: mul512Amd64},
}
