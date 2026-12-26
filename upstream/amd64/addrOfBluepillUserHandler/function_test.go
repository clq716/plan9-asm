//go:build amd64

package kvm

import (
	"reflect"
	"runtime"
	"testing"
)

// bluepillUserHandler stands in for the upstream handler entry whose address the assembly
// takes. The corpus slice only carries the address stub; a distinctive body
// keeps the symbol unique and lets the test observe it being called.
func bluepillUserHandler() {
	bluepillUserHandlerCalls += 0xB1
}

var bluepillUserHandlerCalls uint64

// The assembly loads "$·bluepillUserHandler(SB)", which is the ABI0 entry of the symbol,
// i.e. the function body itself. A Go func value points at the ABIInternal
// wrapper the compiler generates for it, so the two addresses differ.
func TestAddrOfBluepillUserHandler(t *testing.T) {
	const want = "plan9.local/amd64/addrOfBluepillUserHandler.bluepillUserHandler"

	addr := addrOfBluepillUserHandler()
	f := runtime.FuncForPC(addr)
	if f == nil {
		t.Fatalf("addrOfBluepillUserHandler() = %#x is not a Go function address", addr)
	}
	if name := f.Name(); name != want {
		t.Errorf("symbol at %#x is %q, want %q", addr, name, want)
	}
	if entry := f.Entry(); entry != addr {
		t.Errorf("addrOfBluepillUserHandler() = %#x, want the entry %#x of %s", addr, entry, want)
	}
	if wrapper := reflect.ValueOf(bluepillUserHandler).Pointer(); wrapper == addr {
		t.Errorf("addrOfBluepillUserHandler() = %#x is the ABIInternal wrapper, want the ABI0 entry", addr)
	}

	before := bluepillUserHandlerCalls
	bluepillUserHandler()
	if bluepillUserHandlerCalls != before+0xB1 {
		t.Errorf("bluepillUserHandler() did not run: calls = %d, want %d", bluepillUserHandlerCalls, before+0xB1)
	}
}

var addrOfBluepillUserHandlerSink uintptr

func BenchmarkAddrOfBluepillUserHandler(b *testing.B) {
	for i := 0; i < b.N; i++ {
		addrOfBluepillUserHandlerSink = addrOfBluepillUserHandler()
	}
}
