//go:build linux && (amd64 || arm64)

package goroutineid

import (
	"testing"
)

var sink uint64

func provedOffset(tb testing.TB) uintptr {
	tb.Helper()
	var p offsetProof
	var decision int64
	for range proofGoroutines {
		done := make(chan int64, 1)
		go func() { done <- p.observe(stackID(), goidAt) }()
		decision = <-done
	}
	if decision < offsetBias {
		tb.Skip("runtime ID offset could not be verified")
	}
	return uintptr(decision - offsetBias)
}

func TestGoidAt(t *testing.T) {

	offset := provedOffset(t)
	if got, want := goidAt(offset), stackID(); got != want {
		t.Fatalf("got %d want %d", got, want)
	}
}

func BenchmarkGoidAt(b *testing.B) {
	offset := provedOffset(b)
	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		sink = goidAt(offset)
	}
}
