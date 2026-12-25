package mem

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "asimd sve", Fn: countPair2}}

// TestPortLong has more equal pairs than a 16-bit lane can count.
func TestPortLong(t *testing.T) {
	x := make([]byte, 65535*64+4096)
	if got, want := countPair2(x), len(x)/2-1; got != want {
		t.Fatalf("got %d want %d", got, want)
	}
}
