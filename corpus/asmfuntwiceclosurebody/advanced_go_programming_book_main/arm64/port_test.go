//go:build arm64 || plan9_record

package main

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

// The functions under test make a func value out of a closure object; the body
// itself can only be called through such a value.
type portFn = func(p unsafe.Pointer) func() int

// refTwice is the same closure in Go.
func refTwice(x int) func() int {
	return func() int { x *= 2; return x }
}

//go:noinline
func portMany(a, b, c, d, e, f, g, h, i, j, k, l, m, n, o, p, q, r, s, t int) int { return a + t }

// portCall calls f. The original stores its result above the return address as
// well; the call of portMany, which passes arguments on the stack, makes the
// compiler leave room there.
//
//go:noinline
func portCall(f func() int) int {
	if f == nil {
		return portMany(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20)
	}
	return f()
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 200; i++ {
			obj := golden.Place[int](i, 2)
			golden.FillEdge(rng, obj)
			if i%2 == 0 {
				golden.Fill(rng, obj)
			}
			ref := refTwice(obj[1])
			rec.Case(im.Name, "address")
			addr := asmFunTwiceClosureAddr()
			obj[0] = int(addr)
			f := im.Fn(unsafe.Pointer(&obj[0]))
			for call := 0; call < 4; call++ {
				want := ref()
				c := rec.Case(im.Name, fmt.Sprint("call", call), obj[1])
				got := portCall(f)
				if got != want || obj[1] != want || obj[0] != int(addr) {
					t.Fatalf("%s i=%d call %d: returned %#x, captured %#x, want %#x", im.Name, i, call, got, obj[1], want)
				}
				c.Out(got, obj[1])
			}
		}

		// The address is the entry of the body, also through the constructor, and
		// every closure has its own variable.
		c := rec.Case(im.Name, "closures")
		f, g := NewTwiceFunClosure(5), NewTwiceFunClosure(-9)
		addr := asmFunTwiceClosureAddr()
		fn := runtime.FuncForPC(addr)
		if fn == nil || fn.Entry() != addr || !strings.HasSuffix(fn.Name(), ".asmFunTwiceClosureBody") || reflect.ValueOf(f).Pointer() != addr {
			t.Fatalf("%s: %#x is not the entry of the body", im.Name, addr)
		}
		got := []int{portCall(f), portCall(g), portCall(f), portCall(g)}
		if d := golden.Diff(got, []int{10, -18, 20, -36}); d != "" {
			t.Fatalf("%s: %s", im.Name, d)
		}
		c.Out(got)
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		f := fn(unsafe.Pointer(&FunTwiceClosure{F: asmFunTwiceClosureAddr(), X: 1}))
		for i := 0; i < N; i++ {
			portSink += portCall(f)
		}
	})
	golden.Ref(b, "go", "call", 0, func(N int) {
		f := refTwice(1)
		for i := 0; i < N; i++ {
			portSink += portCall(f)
		}
	})
}
