package math

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: archLog}}

// portSubnormal is what archLog returns for a subnormal x > 0.
func portSubnormal(x float64) float64 { return refLog(x) }
