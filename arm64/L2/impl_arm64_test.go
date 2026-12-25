package asm

import (
	"plan9asm/arm64/L2/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve", Fn: L2}}

func init() {
	portOther = func(x, y []float32) (sum float32) {
		n := len(x)
		upstream.L2(&x[0], &y[0], &sum, &n)
		return sum
	}
}
