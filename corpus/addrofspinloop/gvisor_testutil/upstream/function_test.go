//go:build linux && (amd64 || arm64)

package testutil

import (
	"runtime"
	"strings"
	"testing"
)

var sink uintptr

func TestAddrOfSpinLoop(t *testing.T) {

	pc := AddrOfSpinLoop()
	f := runtime.FuncForPC(pc)
	if pc == 0 || pc != AddrOfSpinLoop() || f == nil || f.Entry() != pc {
		t.Fatalf("invalid function address %x", pc)
	}
	if !strings.HasSuffix(strings.TrimSuffix(f.Name(), ".abi0"), ".spinLoop") {
		t.Fatalf("unexpected target %s", f.Name())
	}
}

func BenchmarkAddrOfSpinLoop(b *testing.B) {

	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		sink = AddrOfSpinLoop()
	}
}
