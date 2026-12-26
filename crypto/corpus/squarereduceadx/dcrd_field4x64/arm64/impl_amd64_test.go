//go:build plan9_record

package field4x64

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "adx", Need: "bmi2 adx", Fn: squareReduceADX},
}
