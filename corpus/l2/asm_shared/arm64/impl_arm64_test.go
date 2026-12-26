package asm

import (
	"plan9asm/corpus/l2/asm_shared/arm64/upstream"
	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve", Fn: L2}}

func init() {
	portOther = func(x, y []float32) (sum float32) {
		n := len(x)
		upstream.L2(&x[0], &y[0], &sum, &n)
		return sum
	}
}
