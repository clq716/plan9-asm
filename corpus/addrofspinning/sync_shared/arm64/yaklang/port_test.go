//go:build arm64 || plan9_record

package sync

import (
	"debug/elf"
	"errors"
	"os"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func() *int32

const portOffset = 92 // of the original

// portSched looks up the address of runtime.sched in the symbol table of the
// running program.
func portSched(t *testing.T) uintptr {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	f, err := elf.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	syms, err := f.Symbols()
	if errors.Is(err, elf.ErrNoSymbols) {
		t.Skip("go test strips the symbol table; run: go test -c -o /tmp/t.test && /tmp/t.test")
	}
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range syms {
		if s.Name == "runtime.sched" {
			return uintptr(s.Value)
		}
	}
	t.Fatal("no symbol runtime.sched")
	return 0
}

func TestPort(t *testing.T) {
	sched := portSched(t)
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for i := 0; i < 20; i++ {
			c := rec.Case(im.Name, "offset")
			got := uintptr(unsafe.Pointer(im.Fn())) - sched
			if got != portOffset {
				t.Fatalf("%s: runtime.sched%+d, want %+d", im.Name, int(got), portOffset)
			}
			c.Out(got)
		}
	})
}

var portSink *int32

func BenchmarkPort(b *testing.B) {
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink = fn()
		}
	})
}
