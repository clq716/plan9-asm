//go:build arm64 || plan9_record

package main

import (
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func() uintptr

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for i := 0; i < 20; i++ {
			c := rec.Case(im.Name, "addr")
			addr := im.Fn()
			fn := runtime.FuncForPC(addr)
			if fn == nil || fn.Entry() != addr || !strings.HasSuffix(fn.Name(), ".asmFunTwiceClosureBody") {
				t.Fatalf("%s: %#x is not the entry of asmFunTwiceClosureBody", im.Name, addr)
			}
			// Call it: a func value points to a word that holds the code address.
			before, obj := bodyCalls, &addr
			(*(*func())(unsafe.Pointer(&obj)))()
			if bodyCalls != before+1 {
				t.Fatalf("%s: calling %#x did not run asmFunTwiceClosureBody", im.Name, addr)
			}
			c.Out(fn.Name()[strings.LastIndex(fn.Name(), "."):], bodyCalls-before)
		}
	})
}

var portSink uintptr

func BenchmarkPort(b *testing.B) {
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn()
		}
	})
}
