//go:build amd64 || arm64

// Test of gettid(): must equal syscall.Gettid() (SYS_gettid).
package syswr

import (
	"syscall"
	"testing"
)

func TestGettid(t *testing.T) {
	want := syscall.Gettid()
	got := int(gettid())
	if got != want {
		t.Fatalf("gettid() = %d, want %d (syscall.Gettid)", got, want)
	}
	if got <= 0 {
		t.Fatalf("gettid() = %d, want positive", got)
	}
}

func BenchmarkGettid(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gettid()
	}
}
