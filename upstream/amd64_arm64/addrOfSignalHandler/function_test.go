package safecopy

import (
	"reflect"
	"runtime"
	"testing"
)

// signalHandler stands in for the upstream symbol whose address addrOfSignalHandler returns (upstream
// declaration: func signalHandler()). The corpus slice carries only the address helper, so the
// test provides the symbol and checks the returned address against it.
func signalHandler()  {  }

func TestAddrOfSignalHandler(t *testing.T) {
	addr := addrOfSignalHandler()
	if addr == 0 {
		t.Fatal("addrOfSignalHandler() = 0, want the address of signalHandler")
	}
	sym := runtime.FuncForPC(addr)
	if sym == nil {
		t.Fatalf("runtime.FuncForPC(%#x) = nil, want the signalHandler symbol", addr)
	}
	if got, want := sym.Name(), "plan9.local/amd64_arm64/addrOfSignalHandler.signalHandler"; got != want {
		t.Fatalf("symbol at %#x = %q, want %q", addr, got, want)
	}
	if got := sym.Entry(); got != addr {
		t.Fatalf("symbol entry = %#x, want %#x (the address addrOfSignalHandler returned)", got, addr)
	}
	// The assembly reference resolves to the ABI0 symbol, while a Go func value
	// points at the ABIInternal entry, so the two must differ.
	if internal := reflect.ValueOf(signalHandler).Pointer(); internal == addr {
		t.Fatalf("addrOfSignalHandler() = %#x equals the ABIInternal func value pointer", addr)
	}
	if again := addrOfSignalHandler(); again != addr {
		t.Fatalf("second call = %#x, want %#x", again, addr)
	}
}

func BenchmarkAddrOfSignalHandler(b *testing.B) {
	var addr uintptr
	for i := 0; i < b.N; i++ {
		addr = addrOfSignalHandler()
	}
	if addr == 0 {
		b.Fatal("addrOfSignalHandler() = 0")
	}
}
