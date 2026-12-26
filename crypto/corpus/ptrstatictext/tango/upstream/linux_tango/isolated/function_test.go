//go:build linux && (amd64 || arm64)

package checktest

import (
	"runtime"
	"testing"
	"unsafe"
)

var sink unsafe.Pointer

func TestPtrStaticText(t *testing.T) {

	p := PtrStaticText()
	f := runtime.FuncForPC(uintptr(p))
	if p == nil || p != PtrStaticText() || f == nil || f.Entry() != uintptr(p) {
		t.Fatal("wrong static text")
	}
}

func BenchmarkPtrStaticText(b *testing.B) {

	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		sink = PtrStaticText()
	}
}
