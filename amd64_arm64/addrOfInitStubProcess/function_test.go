package systrap

import (
	"reflect"
	"runtime"
	"testing"
)

// initStubProcess stands in for the upstream symbol whose address addrOfInitStubProcess returns (upstream
// declaration: func initStubProcess()). The corpus slice carries only the address helper, so the
// test provides the symbol and checks the returned address against it.
func initStubProcess()  {  }

func TestAddrOfInitStubProcess(t *testing.T) {
	addr := addrOfInitStubProcess()
	if addr == 0 {
		t.Fatal("addrOfInitStubProcess() = 0, want the address of initStubProcess")
	}
	sym := runtime.FuncForPC(addr)
	if sym == nil {
		t.Fatalf("runtime.FuncForPC(%#x) = nil, want the initStubProcess symbol", addr)
	}
	if got, want := sym.Name(), "plan9.local/amd64_arm64/addrOfInitStubProcess.initStubProcess"; got != want {
		t.Fatalf("symbol at %#x = %q, want %q", addr, got, want)
	}
	if got := sym.Entry(); got != addr {
		t.Fatalf("symbol entry = %#x, want %#x (the address addrOfInitStubProcess returned)", got, addr)
	}
	// The assembly reference resolves to the ABI0 symbol, while a Go func value
	// points at the ABIInternal entry, so the two must differ.
	if internal := reflect.ValueOf(initStubProcess).Pointer(); internal == addr {
		t.Fatalf("addrOfInitStubProcess() = %#x equals the ABIInternal func value pointer", addr)
	}
	if again := addrOfInitStubProcess(); again != addr {
		t.Fatalf("second call = %#x, want %#x", again, addr)
	}
}

func BenchmarkAddrOfInitStubProcess(b *testing.B) {
	var addr uintptr
	for i := 0; i < b.N; i++ {
		addr = addrOfInitStubProcess()
	}
	if addr == 0 {
		b.Fatal("addrOfInitStubProcess() = 0")
	}
}
