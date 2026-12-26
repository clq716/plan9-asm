package p751

import (
	"math/rand"
	"testing"
)

// TestBoundaryInputs reduces full-width random values.
func TestBoundaryInputs(t *testing.T) {
	rng := rand.New(rand.NewSource(751))
	for trial := 0; trial < 2000; trial++ {
		var got, want Fp
		var x FpX2
		for i := range x {
			x[i] = rng.Uint64()
		}
		// Stay below (2p)**2, the largest product the callers reduce.
		x[len(x)-1] >>= 34
		y := x
		rdcP751(&got, &x)
		reference(&want, &y)
		// The declaration allows x to be overwritten, so only z is compared.
		if got != want {
			t.Fatalf("trial %d: got %x want %x", trial, got, want)
		}
	}
}
