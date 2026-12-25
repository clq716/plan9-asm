package xor

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "asimd sve", Fn: xorBytesSVE}}

// TestPortEmpty covers n == 0, for which the amd64 original does not return.
func TestPortEmpty(t *testing.T) {
	golden.Require(t, impls)
	dst := []byte{1}
	xorBytesSVE(&dst[0], &dst[0], &dst[0], 0)
	if dst[0] != 1 {
		t.Fatal("a byte was written for n == 0")
	}
}
