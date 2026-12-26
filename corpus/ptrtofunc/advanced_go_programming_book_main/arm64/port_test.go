//go:build arm64 || plan9_record

package main

import (
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(p unsafe.Pointer) func() int

func refPtrToFunc(p unsafe.Pointer) func() int { return *(*func() int)(unsafe.Pointer(&p)) }

// portObject returns the closure object of f.
func portObject(f func() int) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&f)) }

func portSeven() int { return 7 }

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		same := func(p unsafe.Pointer) func() int {
			f := im.Fn(p)
			if portObject(f) != p || portObject(refPtrToFunc(p)) != p {
				t.Fatalf("%s: %p became %p", im.Name, p, portObject(f))
			}
			return f
		}
		for i := 0; i < 100; i++ {
			x := int(rng.Uint64())
			counter := func() int { x += i; return x }
			c := rec.Case(im.Name, "closure", x, i)
			f := same(portObject(counter))
			want := x + i
			if got := f(); got != want || x != want {
				t.Fatalf("%s: closure returned %d and left %d, want %d", im.Name, got, x, want)
			}
			c.Out(x, counter())
		}
		c := rec.Case(im.Name, "function")
		c.Out(same(portObject(portSeven))())
		c = rec.Case(im.Name, "nil")
		c.Out(same(nil) == nil)
	})
}

var portSink func() int

func BenchmarkPort(b *testing.B) {
	p := portObject(portSeven)
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink = fn(p)
		}
	})
	golden.Ref(b, "go", "call", 0, func(N int) {
		for i := 0; i < N; i++ {
			portSink = refPtrToFunc(p)
		}
	})
}
