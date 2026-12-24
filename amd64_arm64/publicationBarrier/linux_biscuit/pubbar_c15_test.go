package runtime

import (
	"runtime"
	"sync/atomic"
	"testing"
)

// publicationBarrier orders all preceding writes before any following write
// (on amd64 it is a compiler barrier, on arm64 DMB ST). The observable
// contracts are: caller state is untouched, and a value published after the
// barrier is always visible with its initialization writes complete.
func TestPublicationBarrierKeepsCallerState(t *testing.T) {
	const n = 4096
	acc := 0
	for i := 1; i <= n; i++ {
		before := acc
		publicationBarrier()
		if acc != before {
			t.Fatalf("iteration %d: accumulator changed across the barrier: %d -> %d", i, before, acc)
		}
		acc += i
	}
	if want := n * (n + 1) / 2; acc != want {
		t.Fatalf("sum = %d, want %d", acc, want)
	}
}

func TestPublicationBarrierOrdersPublication(t *testing.T) {
	const rounds = 128
	for round := 0; round < rounds; round++ {
		want := uint64(round)*0x9e3779b97f4a7c15 + 1
		var published uint64
		var ready atomic.Bool
		go func() {
			published = want
			publicationBarrier()
			ready.Store(true)
		}()
		for !ready.Load() {
			runtime.Gosched()
		}
		if got := published; got != want {
			t.Fatalf("round %d: observed published value %#x before initialization, want %#x", round, got, want)
		}
	}
}

func TestPublicationBarrier(t *testing.T) {
	// Repeated execution from concurrent goroutines must not fault or hang.
	done := make(chan struct{})
	go func() {
		for i := 0; i < 10000; i++ {
			publicationBarrier()
		}
		close(done)
	}()
	for i := 0; i < 10000; i++ {
		publicationBarrier()
	}
	<-done
}

func BenchmarkPublicationBarrier(b *testing.B) {
	for i := 0; i < b.N; i++ {
		publicationBarrier()
	}
}
