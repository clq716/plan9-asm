package ptrace

import (
	"reflect"
	"runtime"
	"testing"
)

// stub stands in for the upstream symbol whose address addrOfStub returns (upstream
// declaration: func stub()). The corpus slice carries only the address helper, so the
// test provides the symbol and checks the returned address against it.
func stub()  {  }

func TestAddrOfStub(t *testing.T) {
	addr := addrOfStub()
	if addr == 0 {
		t.Fatal("addrOfStub() = 0, want the address of stub")
	}
	sym := runtime.FuncForPC(addr)
	if sym == nil {
		t.Fatalf("runtime.FuncForPC(%#x) = nil, want the stub symbol", addr)
	}
	if got, want := sym.Name(), "plan9.local/amd64_arm64/addrOfStub.stub"; got != want {
		t.Fatalf("symbol at %#x = %q, want %q", addr, got, want)
	}
	if got := sym.Entry(); got != addr {
		t.Fatalf("symbol entry = %#x, want %#x (the address addrOfStub returned)", got, addr)
	}
	// The assembly reference resolves to the ABI0 symbol, while a Go func value
	// points at the ABIInternal entry, so the two must differ.
	if internal := reflect.ValueOf(stub).Pointer(); internal == addr {
		t.Fatalf("addrOfStub() = %#x equals the ABIInternal func value pointer", addr)
	}
	if again := addrOfStub(); again != addr {
		t.Fatalf("second call = %#x, want %#x", again, addr)
	}
}

func BenchmarkAddrOfStub(b *testing.B) {
	var addr uintptr
	for i := 0; i < b.N; i++ {
		addr = addrOfStub()
	}
	if addr == 0 {
		b.Fatal("addrOfStub() = 0")
	}
}
