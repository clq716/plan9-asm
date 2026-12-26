//go:build linux && (amd64 || arm64)

package testutil

import (
	"os"
	"testing"
)

func TestGetpid(t *testing.T) {

	before := os.Getpid()
	Getpid()
	if before <= 0 || os.Getpid() != before {
		t.Fatal("unexpected process identity")
	}
}

func BenchmarkGetpid(b *testing.B) {

	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		Getpid()
	}
}
