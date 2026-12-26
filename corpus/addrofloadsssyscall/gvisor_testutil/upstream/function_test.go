//go:build linux && amd64

package testutil

import (
	"runtime"
	"strings"
	"testing"
)

var sink uintptr

func TestAddrOfLoadSSSyscall(t *testing.T) {

	pc := AddrOfLoadSSSyscall()
	f := runtime.FuncForPC(pc)
	if pc == 0 || pc != AddrOfLoadSSSyscall() || f == nil || f.Entry() != pc {
		t.Fatalf("invalid function address %x", pc)
	}
	if !strings.HasSuffix(strings.TrimSuffix(f.Name(), ".abi0"), ".loadSSSyscall") {
		t.Fatalf("unexpected target %s", f.Name())
	}
}

func BenchmarkAddrOfLoadSSSyscall(b *testing.B) {

	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		sink = AddrOfLoadSSSyscall()
	}
}
