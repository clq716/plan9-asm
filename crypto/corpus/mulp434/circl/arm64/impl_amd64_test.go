//go:build plan9_record

package p434

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "mulq", Enable: func() { HasADXandBMI2 = false }, Fn: mulP434},
	{Name: "mulx", Need: "bmi2 adx", Enable: func() { HasADXandBMI2 = true }, Fn: mulP434},
}
