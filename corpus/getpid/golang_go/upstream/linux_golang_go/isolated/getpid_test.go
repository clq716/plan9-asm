//go:build amd64 || arm64

// Test of getpid(): must equal os.Getpid(). Explicit expected value.
package syswr

import (
	"os"
	"testing"
)

func TestGetpid(t *testing.T) {
	want := os.Getpid()
	got := getpid()
	if got != want {
		t.Fatalf("getpid() = %d, want %d (os.Getpid)", got, want)
	}
}

func BenchmarkGetpid(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		getpid()
	}
}
