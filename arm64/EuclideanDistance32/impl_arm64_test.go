package calc

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve", Fn: __euclideanDistance32SVE}}

// TestPortAnyLength covers the lengths that amd64 does not accept.
func TestPortAnyLength(t *testing.T) {
	portPosition(t, golden.Lens(70, 100, 128, 200))
}
