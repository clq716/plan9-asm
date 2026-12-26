package atomic

import (
	"sync"
	syncatomic "sync/atomic"
	"testing"
	"unsafe"
)

// Cas64 stands in for the symbol the arm64 slice tail-jumps to (upstream
// runtime/internal/atomic.Cas64). Its ABI0 frame matches Casp1: three 8-byte
// arguments and a one-byte result at offset 24.
func Cas64(ptr *uint64, old, new uint64) bool {
	return syncatomic.CompareAndSwapUint64(ptr, old, new)
}

func TestCasp1SwapsOnMatch(t *testing.T) {
	first, second := new(int), new(int)
	slot := unsafe.Pointer(first)
	if !Casp1(&slot, unsafe.Pointer(first), unsafe.Pointer(second)) {
		t.Fatal("Casp1 reported failure for a matching old value")
	}
	if slot != unsafe.Pointer(second) {
		t.Fatalf("slot = %p, want %p", slot, unsafe.Pointer(second))
	}
}

func TestCasp1KeepsValueOnMismatch(t *testing.T) {
	first, second, third := new(int), new(int), new(int)
	slot := unsafe.Pointer(first)
	if Casp1(&slot, unsafe.Pointer(second), unsafe.Pointer(third)) {
		t.Fatal("Casp1 swapped although the old value did not match")
	}
	if slot != unsafe.Pointer(first) {
		t.Fatalf("slot = %p, want the untouched %p", slot, unsafe.Pointer(first))
	}
	if Casp1(&slot, unsafe.Pointer(second), unsafe.Pointer(third)) {
		t.Fatal("Casp1 swapped although the old value did not match")
	}
	if slot != unsafe.Pointer(first) {
		t.Fatalf("slot = %p, want the untouched %p", slot, unsafe.Pointer(first))
	}
}

// Only one of many concurrent callers may observe the initial value and swap.
func TestCasp1SingleWinner(t *testing.T) {
	const goroutines = 8
	targets := make([]*int, goroutines)
	for i := range targets {
		targets[i] = new(int)
	}
	start := unsafe.Pointer(new(int))
	slot := start

	var wg sync.WaitGroup
	var wins syncatomic.Int32
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func(target *int) {
			defer wg.Done()
			if Casp1(&slot, start, unsafe.Pointer(target)) {
				wins.Add(1)
			}
		}(targets[i])
	}
	wg.Wait()

	if got := wins.Load(); got != 1 {
		t.Fatalf("successful swaps = %d, want 1", got)
	}
	var found bool
	for _, target := range targets {
		if slot == unsafe.Pointer(target) {
			found = true
		}
	}
	if !found {
		t.Fatalf("slot = %p is not one of the installed targets", slot)
	}
}

func BenchmarkCasp1(b *testing.B) {
	first, second := new(int), new(int)
	slot := unsafe.Pointer(first)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !Casp1(&slot, unsafe.Pointer(first), unsafe.Pointer(second)) {
			b.Fatal("expected swap")
		}
		first, second = second, first
	}
}
