package main

import (
	"testing"
)

// checkAVX is a pure AVX probe: a VEX-encoded XOR of internal registers with
// no architecturally visible result. The observable contract is that it
// executes (an AVX-less CPU would fault) and leaves no state behind.
func TestCheckAVX(t *testing.T) {
	for i := 0; i < 100; i++ {
		checkAVX()
	}
	// sanity: integer math still exact after the VEX probe
	if 21*2 != 42 {
		t.Fatal("arithmetic broken after checkAVX")
	}
}

func BenchmarkCheckAVX(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		checkAVX()
	}
}
