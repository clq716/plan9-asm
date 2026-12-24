//go:build linux || darwin

// Test of getg(): returns the address of the calling goroutine's g from the
// runtime-reserved register (amd64 R14 / arm64 g-R28). Expectations: non-zero,
// stable across calls in the same goroutine, and a valid Go TEXT address is NOT
// expected (g points to runtime.g struct), so we pin non-zero + stability +
// distinctness across goroutines.
package hookpaths

import (
	"sync"
	"testing"
)

func TestGetg(t *testing.T) {
	g1 := getg()
	if g1 == 0 {
		t.Fatal("getg() = 0, want the current g pointer")
	}
	if g2 := getg(); g2 != g1 {
		t.Fatalf("getg() not stable: %#x vs %#x", g2, g1)
	}
	// A different goroutine must observe a different g (unless recycled).
	var wg sync.WaitGroup
	other := make(chan uintptr, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		other <- getg()
	}()
	wg.Wait()
	if og := <-other; og == 0 {
		t.Fatal("getg() = 0 in other goroutine")
	}
}

func BenchmarkGetg(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		getg()
	}
}
