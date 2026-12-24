package main

import (
	"runtime"
	"strings"
	"testing"
)

// asmFunTwiceClosureBody stands in for the sibling directory's TEXT symbol
// (amd64/asmFunTwiceClosureBody/asmFunTwiceClosureBody_amd64.s) that
// asmFunTwiceClosureAddr_amd64.s references via its package-relative symbol;
// the two slice dirs are separate modules, so the test provides the symbol.
func asmFunTwiceClosureBody() {}

// asmFunTwiceClosureAddr returns the code address of asmFunTwiceClosureBody.
func TestAsmFunTwiceClosureAddr(t *testing.T) {
	addr := asmFunTwiceClosureAddr()
	if addr == 0 {
		t.Fatal("asmFunTwiceClosureAddr() = 0")
	}
	sym := runtime.FuncForPC(addr)
	if sym == nil {
		t.Fatalf("runtime.FuncForPC(%#x) = nil", addr)
	}
	if !strings.HasSuffix(sym.Name(), ".asmFunTwiceClosureBody") {
		t.Fatalf("symbol at %#x = %q, want suffix .asmFunTwiceClosureBody", addr, sym.Name())
	}
	if again := asmFunTwiceClosureAddr(); again != addr {
		t.Fatalf("unstable: %#x vs %#x", again, addr)
	}
}

func BenchmarkAsmFunTwiceClosureAddr(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sink = asmFunTwiceClosureAddr()
	}
}

var sink uintptr
