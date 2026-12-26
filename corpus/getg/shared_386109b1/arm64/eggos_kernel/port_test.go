//go:build arm64 || plan9_record

package kernel

import (
	"sync"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func() uintptr

// portStack is the beginning of runtime.g: the bounds of the goroutine's stack.
type portStack struct{ lo, hi uintptr }

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		// Every goroutine must get a g of its own, whose stack holds its variables.
		const n = 40
		c := rec.Case(im.Name, "goroutines")
		var gs [n]unsafe.Pointer
		var wrong [n]bool
		var ready, done sync.WaitGroup
		ready.Add(n)
		done.Add(n)
		for i := range gs {
			go func() {
				defer done.Done()
				g := unsafe.Add(unsafe.Pointer(nil), im.Fn())
				gs[i] = g
				ready.Done()
				ready.Wait() // all goroutines are alive now, and may continue on another thread
				var local int
				s, at := (*portStack)(g), uintptr(unsafe.Pointer(&local))
				wrong[i] = g != unsafe.Add(unsafe.Pointer(nil), im.Fn()) || at < s.lo || at >= s.hi
			}()
		}
		done.Wait()
		seen := map[unsafe.Pointer]bool{}
		for i, g := range gs {
			if wrong[i] || g == nil {
				t.Fatalf("%s: goroutine %d got %p, not its own g", im.Name, i, g)
			}
			seen[g] = true
		}
		if len(seen) != n {
			t.Fatalf("%s: %d goroutines share %d values", im.Name, n, len(seen))
		}
		c.Out(len(seen), wrong[:])
	})
}

var portSink uintptr

func BenchmarkPort(b *testing.B) {
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink = fn()
		}
	})
}
