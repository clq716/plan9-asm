//go:build linux && amd64

package testutil

import (
	"runtime"
	"strings"
	"testing"
)

var sink uintptr

func TestAddrOfLoadSSInt3(t *testing.T) {

	pc := AddrOfLoadSSInt3()
	f := runtime.FuncForPC(pc)
	if pc == 0 || pc != AddrOfLoadSSInt3() || f == nil || f.Entry() != pc {
		t.Fatalf("invalid function address %x", pc)
	}
	if !strings.HasSuffix(strings.TrimSuffix(f.Name(), ".abi0"), ".loadSSInt3") {
		t.Fatalf("unexpected target %s", f.Name())
	}
}

func BenchmarkAddrOfLoadSSInt3(b *testing.B) {

	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		sink = AddrOfLoadSSInt3()
	}
}
