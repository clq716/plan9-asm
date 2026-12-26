//go:build linux && (amd64 || arm64)

package testutil

import (
	"testing"
)

var sink bool

func TestFloatingPointWorks(t *testing.T) {

	if !FloatingPointWorks() {
		t.Fatal("floating-point value changed")
	}
}

func BenchmarkFloatingPointWorks(b *testing.B) {

	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		sink = FloatingPointWorks()
	}
}
