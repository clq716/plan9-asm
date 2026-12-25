package main

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "arm64", Fn: ptrToFunc},
}

// portFrame keeps y at the bottom of its frame while f runs, where an ABI0
// function would put its result.
//
//go:noinline
func portFrame(f func() int, x int) (r, y int) {
	y = x * 0x1234567
	r = f()
	return r, y
}

// TestPortFrame checks that the caller's variables survive the call. With the
// original on amd64 y becomes a copy of r.
func TestPortFrame(t *testing.T) {
	for x := 1; x < 100; x++ {
		if r, y := portFrame(NewTwiceFunClosure(x), x); r != 2*x || y != x*0x1234567 {
			t.Fatalf("x=%d: result %d, variable of the caller %#x, want %#x", x, r, y, x*0x1234567)
		}
	}
}
