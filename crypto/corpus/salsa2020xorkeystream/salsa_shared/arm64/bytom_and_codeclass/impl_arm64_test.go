package salsa

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: salsa2020XORKeyStream},
}

// TestPortCounter covers the counters for which the original is wrong.
func TestPortCounter(t *testing.T) {
	rng := golden.NewRand(3)
	for n := 64; n <= 2048; n += 64 {
		for _, ctr := range []uint64{rng.Uint64(), 1<<32 - 1 - rng.Uint64()%8, 1<<64 - 1 - rng.Uint64()%8} {
			if b := portWrongBlock(salsa2020XORKeyStream, n, ctr); b >= 0 {
				t.Fatalf("n=%d counter=%#x: block %d is wrong", n, ctr, b)
			}
		}
	}
}
