//go:build linux && amd64

package gomonkey

import (
	"runtime"
	"testing"
)

var sink uintptr

func TestAmd64TrampolineBase(t *testing.T) {

	base := amd64TrampolineBase()
	fn := runtime.FuncForPC(base)
	second := runtime.FuncForPC(base + 2*16)
	if base == 0 || fn == nil || fn.Entry() != base || second == nil || second.Entry() != base {
		t.Fatal("wrong function metadata")
	}
}

func BenchmarkAmd64TrampolineBase(b *testing.B) {

	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		sink = amd64TrampolineBase()
	}
}
