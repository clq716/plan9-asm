package sync

import (
	stdsync "sync"
	"sync/atomic"
	"testing"
)

// MemoryFenceReads is NOSPLIT|NOFRAME with a $0-0 frame on both architectures,
// so it must leave caller registers and the stack untouched.
func TestMemoryFenceReadsKeepsCallerState(t *testing.T) {
	const n = 4096
	acc := 0
	for i := 1; i <= n; i++ {
		before := acc
		MemoryFenceReads()
		if acc != before {
			t.Fatalf("iteration %d: accumulator changed across the fence: %d -> %d", i, before, acc)
		}
		acc += i
	}
	if want := n * (n + 1) / 2; acc != want {
		t.Fatalf("sum = %d, want %d", acc, want)
	}
}

// A load issued after the fence must not be reordered before a load issued
// before it, so a reader fencing between two loads never sees the shared
// counter go backwards. amd64 only needs the compiler barrier, arm64 issues
// DMB ISHLD.
func TestMemoryFenceReadsOrdersLoads(t *testing.T) {
	const writers = 4
	const steps = 50000

	var counter atomic.Uint64
	var done atomic.Bool
	var violated atomic.Bool
	var wg stdsync.WaitGroup

	wg.Add(writers)
	for i := 0; i < writers; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < steps; j++ {
				counter.Add(1)
				MemoryFenceReads()
			}
		}()
	}

	readerDone := make(chan struct{})
	go func() {
		defer close(readerDone)
		var prev uint64
		for !done.Load() {
			first := counter.Load()
			MemoryFenceReads()
			second := counter.Load()
			if second < first || first < prev {
				violated.Store(true)
				return
			}
			prev = second
		}
	}()

	wg.Wait()
	done.Store(true)
	<-readerDone

	if violated.Load() {
		t.Fatal("observed a load ordered before an earlier load")
	}
	if got, want := counter.Load(), uint64(writers*steps); got != want {
		t.Fatalf("counter = %d, want %d", got, want)
	}
}

func BenchmarkMemoryFenceReads(b *testing.B) {
	for i := 0; i < b.N; i++ {
		MemoryFenceReads()
	}
}
