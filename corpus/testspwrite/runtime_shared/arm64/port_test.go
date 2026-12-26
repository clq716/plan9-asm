//go:build arm64 || plan9_record

package runtime

import (
	"reflect"
	"runtime"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func()

// portEntry returns the entry address of the assembly function. A Go function value
// leads to a wrapper of the same name, so look for the other function with that name
// nearby; go test strips the symbol table, but not the table behind FuncForPC.
func portEntry(t *testing.T, fn portFn) uintptr {
	wrapper := reflect.ValueOf(fn).Pointer()
	name := runtime.FuncForPC(wrapper).Name()
	for d := uintptr(0); d < 1<<20; d += 4 {
		for _, pc := range []uintptr{wrapper + d, wrapper - d} {
			if f := runtime.FuncForPC(pc); f != nil && f.Name() == name && f.Entry() != runtime.FuncForPC(wrapper).Entry() {
				return f.Entry()
			}
		}
	}
	t.Fatal("no assembly function " + name)
	return 0
}

// portGrow calls fn on the stack of a new goroutine and reports whether the stack
// moved and the variables survived.
//
//go:noinline
func portGrow(fn portFn, depth int, fill uint64) (moved, intact bool) {
	var local [16]uint64
	for i := range local {
		local[i] = fill * uint64(i+1)
	}
	if depth > 0 {
		moved, intact = portGrow(fn, depth-1, fill+1)
	} else {
		at := uintptr(unsafe.Pointer(&local))
		fn()
		moved = at != uintptr(unsafe.Pointer(&local))
		intact = true
	}
	for i := range local {
		intact = intact && local[i] == fill*uint64(i+1)
	}
	return moved, intact
}

func TestPort(t *testing.T) {
	const spWrite = 2 // abi.FuncFlagSPWrite
	entry := portEntry(t, testSPWrite)
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		c := rec.Case(im.Name, "marked SPWRITE")
		fn := runtime.FuncForPC(entry)
		if fn == nil || fn.Entry() != entry {
			t.Fatalf("%s: no function at %#x", im.Name, entry)
		}
		// runtime._func: nine 32-bit words, startLine, funcID, flag
		flag := *(*uint8)(unsafe.Add(unsafe.Pointer(fn), 41))
		if flag&spWrite == 0 {
			t.Errorf("%s: flags %#x lack SPWRITE", im.Name, flag)
		}
		c.Out(flag & spWrite)

		// Growing the stack in the prologue unwinds it from this function.
		for depth := 0; depth < 8; depth++ {
			c := rec.Case(im.Name, "grow", depth)
			var moved, intact bool
			done := make(chan bool)
			go func() {
				moved, intact = portGrow(im.Fn, depth, 0x9e3779b97f4a7c15)
				done <- true
			}()
			<-done
			if !moved || !intact {
				t.Fatalf("%s depth %d: stack moved %v, variables intact %v", im.Name, depth, moved, intact)
			}
			c.Out(moved, intact)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn()
		}
	})
	golden.Bench(b, impls, "new-goroutine", 0, func(fn portFn, N int) {
		done := make(chan bool)
		for i := 0; i < N; i++ {
			go func() { fn(); done <- true }()
			<-done
		}
	})
}
