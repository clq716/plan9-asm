package main

import (
	"testing"
	"unsafe"
)

// funcvalPtr returns the funcval object pointer stored in a Go func value.
// unsafe.Pointer(&f) points at the funcval pointer; dereferencing yields the
// object pointer, which is what ptrToFunc's caller in the upstream example
// passes (a closure object holding F and captured variables).
func funcvalPtr(f func() int) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&f))
}

func answer() int { return 42 }

func seven() int { return 7 }

func makeCounter(start int) func() int {
	x := start
	return func() int {
		x++
		return x
	}
}

// ptrToFunc returns the func value whose funcval object is exactly the pointer
// passed in: the upstream closure example stores the entry address and captured
// state in that object and hands its address to ptrToFunc.
func TestPtrToFunc(t *testing.T) {
	// Plain function value (static funcval).
	for _, c := range []struct {
		f    func() int
		want int
	}{
		{answer, 42},
		{seven, 7},
	} {
		wantVAL := funcvalPtr(c.f)
		g := ptrToFunc(wantVAL)
		if got := funcvalPtr(g); got != wantVAL {
			t.Errorf("ptrToFunc(%p) funcval = %p, want %p", wantVAL, got, wantVAL)
		}
		if got := g(); got != c.want {
			t.Errorf("ptrToFunc(%p)() = %d, want %d", wantVAL, got, c.want)
		}
	}
	// Closure object: returned func must share the captured state.
	orig := makeCounter(10)
	p := funcvalPtr(orig)
	g := ptrToFunc(p)
	if funcvalPtr(g) != p {
		t.Fatalf("closure funcval changed: got %p want %p", funcvalPtr(g), p)
	}
	if got := orig(); got != 11 {
		t.Fatalf("orig() = %d, want 11", got)
	}
	if got := g(); got != 12 {
		t.Fatalf("closure via ptrToFunc = %d, want 12 (shared state)", got)
	}
	if got := orig(); got != 13 {
		t.Fatalf("orig() after ptrToFunc call = %d, want 13", got)
	}
	// A second closure object with a different capture is independent.
	other := makeCounter(100)
	g2 := ptrToFunc(funcvalPtr(other))
	if funcvalPtr(g2) == p {
		t.Fatalf("two closures share funcval pointer %p", p)
	}
	if got := g2(); got != 101 {
		t.Fatalf("second closure = %d, want 101", got)
	}
	// nil closure object: asm only moves the pointer, so the returned func value
	// carries a nil funcval pointer.
	if gz := ptrToFunc(nil); funcvalPtr(gz) != nil {
		t.Fatalf("ptrToFunc(nil) funcval = %p, want nil", funcvalPtr(gz))
	}
}

var ptrToFuncSink int

func BenchmarkPtrToFunc(b *testing.B) {
	c := makeCounter(0)
	p := funcvalPtr(c)
	for i := 0; i < b.N; i++ {
		g := ptrToFunc(p)
		ptrToFuncSink += int(uintptr(funcvalPtr(g)) & 1)
	}
	_ = ptrToFuncSink
}
