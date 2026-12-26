//go:build linux && (amd64 || arm64)

package testutil

import (
	"runtime"
	"strings"
	"testing"
)

var sink uintptr

func TestAddrOfTwiddleRegsFault(t *testing.T) {

	pc := AddrOfTwiddleRegsFault()
	f := runtime.FuncForPC(pc)
	if pc == 0 || pc != AddrOfTwiddleRegsFault() || f == nil || f.Entry() != pc {
		t.Fatalf("invalid function address %x", pc)
	}
	if !strings.HasSuffix(strings.TrimSuffix(f.Name(), ".abi0"), ".twiddleRegsFault") {
		t.Fatalf("unexpected target %s", f.Name())
	}
}

func BenchmarkAddrOfTwiddleRegsFault(b *testing.B) {

	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		sink = AddrOfTwiddleRegsFault()
	}
}
