//go:build amd64 || arm64

// Test of getG(): returns the current g pointer from the runtime-reserved
// register (amd64 R14 / arm64 g-R28). Expectations: non-zero, stable within
// the same goroutine, valid in a spawned goroutine.
package tool

import (
	"sync"
	"testing"
)

func TestGetG(t *testing.T) {
	g1 := uintptr(getG())
	if g1 == 0 {
		t.Fatal("getG() == 0, want the current g pointer")
	}
	if g2 := uintptr(getG()); g2 != g1 {
		t.Fatalf("getG() not stable: 0x%x vs 0x%x", g2, g1)
	}
	var wg sync.WaitGroup
	other := make(chan uintptr, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		other <- uintptr(getG())
	}()
	wg.Wait()
	if og := <-other; og == 0 {
		t.Fatal("getG() = 0 in other goroutine")
	}
}

func BenchmarkGetG(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		getG()
	}
}
