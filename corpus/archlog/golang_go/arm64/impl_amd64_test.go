//go:build plan9_record

package math

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "sse2", Fn: archLog}}

// portSubnormal is what archLog returns for a subnormal x > 0: the leading zeros
// of the fraction are not removed, instead an implicit leading 1 is assumed.
func portSubnormal(x float64) float64 {
	return refLogParts(0.5+x*0x1p1021, -1022)
}
