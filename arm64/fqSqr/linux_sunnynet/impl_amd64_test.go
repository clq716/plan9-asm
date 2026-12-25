package fourq

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "legacy", Enable: func() { hasBMI2 = false }, Fn: fqSqr},
	{Name: "bmi2", Need: "bmi2", Enable: func() { hasBMI2 = true }, Fn: fqSqr},
}
