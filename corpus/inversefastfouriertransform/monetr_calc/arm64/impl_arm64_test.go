package calc

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Need: "fcma", Fn: __inverseFastFourierTransformNEON},
}
