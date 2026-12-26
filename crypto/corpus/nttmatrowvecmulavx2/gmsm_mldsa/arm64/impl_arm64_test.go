package mldsa

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: nttMatRowVecMulNEON},
}

// TestPortUnreduced includes the inputs for which the AVX2 version returns values from q upwards.
func TestPortUnreduced(t *testing.T) {
	found := 0
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		portCases(t, im, nil, func(x, y []nttElement) {
			for i := range x[0] {
				if !portAVX2Reduces(x, y, i) {
					found++
				}
			}
		})
	})
	if found == 0 {
		t.Fatal("no such input")
	}
}
