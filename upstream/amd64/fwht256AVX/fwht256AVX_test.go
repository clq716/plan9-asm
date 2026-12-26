package compression

import (
	"math"
	"testing"
)

// refFWHT is the standard unnormalized Walsh-Hadamard transform with the
// same pre-scaling as the assembly (scale applied to every input before the
// butterflies), matching upstream weaviate's pure Go implementation.
func refFWHT(x []float32) {
	n := len(x)
	for h := 1; h < n; h *= 2 {
		for i := 0; i < n; i += h * 2 {
			for j := i; j < i+h; j++ {
				a, b := x[j], x[j+h]
				x[j] = a + b
				x[j+h] = a - b
			}
		}
	}
}

const fwhtN = 256

var fwhtScale = float32(math.Ldexp(1, -4)) // 0.0625 (1/16)

func fwhtCall(x []float32) { fwht256AVX(&x[0]) }

func TestFWHTImpulse(t *testing.T) {
	// impulse input: FWHT output is exactly +scale everywhere (delta
	// transforms to the all-ones vector), exact in float32 arithmetic.
	x := make([]float32, fwhtN)
	x[0] = 1
	fwhtCall(x)
	for i := range x {
		if x[i] != fwhtScale {
			t.Fatalf("impulse: x[%d] = %v, want %v", i, x[i], fwhtScale)
		}
	}
}

func TestFWHTRandom(t *testing.T) {
	x := make([]float32, fwhtN)
	seed := uint64(0xABCD)
	for i := range x {
		seed = seed*6364136223846793005 + 1442695040888963407
		x[i] = float32(int32(seed>>33)) / 4096.0
	}
	ref := make([]float32, fwhtN)
	copy(ref, x)
	for i := range ref {
		ref[i] *= fwhtScale
	}
	refFWHT(ref)
	fwhtCall(x)
	var maxAbs float32
	for i := range x {
		d := x[i] - ref[i]
		if d < 0 {
			d = -d
		}
		if d > maxAbs {
			maxAbs = d
		}
	}
	if maxAbs > 1e-3 {
		t.Fatalf("max abs diff = %v, want <= 1e-3", maxAbs)
	}
}

func BenchmarkFWHT(b *testing.B) {
	x := make([]float32, fwhtN)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fwhtCall(x)
	}
}
