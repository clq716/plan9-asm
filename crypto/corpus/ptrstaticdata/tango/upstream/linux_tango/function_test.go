//go:build linux && (amd64 || arm64)

package checktest

import (
	"testing"
)

var sink *uint32

func TestPtrStaticData(t *testing.T) {

	p := PtrStaticData()
	if p == nil || *p != 10 || p != PtrStaticData() {
		t.Fatal("wrong static data")
	}
}

func BenchmarkPtrStaticData(b *testing.B) {

	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		sink = PtrStaticData()
	}
}
