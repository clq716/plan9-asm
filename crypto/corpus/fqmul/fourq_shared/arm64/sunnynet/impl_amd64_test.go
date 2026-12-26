//go:build plan9_record

package fourq

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "legacy", Enable: func() { hasBMI2 = false }, Fn: fqMul},
	{Name: "bmi2", Need: "bmi2", Enable: func() { hasBMI2 = true }, Fn: fqMul},
}
