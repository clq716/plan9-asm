//go:build plan9_record

package salsa

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: salsa2020XORKeyStream},
}

// TestPortDefect shows the defect of the original: with four blocks at a time the
// high half of the counter is added more than once.
func TestPortDefect(t *testing.T) {
	for _, c := range []struct {
		n    int
		ctr  uint64
		want int
	}{{192, 1 << 32, -1}, {256, 0, -1}, {256, 1 << 32, 2}, {256, 1<<32 - 1, 2}} {
		if got := portWrongBlock(salsa2020XORKeyStream, c.n, c.ctr); got != c.want {
			t.Errorf("n=%d counter=%#x: first wrong block %d, expected %d", c.n, c.ctr, got, c.want)
		}
	}
}
