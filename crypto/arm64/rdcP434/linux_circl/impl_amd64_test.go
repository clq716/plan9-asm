package p434

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "mulq", Enable: func() { HasADXandBMI2 = false }, Fn: rdcP434},
	{Name: "mulx", Need: "bmi2 adx", Enable: func() { HasADXandBMI2 = true }, Fn: rdcP434},
}
