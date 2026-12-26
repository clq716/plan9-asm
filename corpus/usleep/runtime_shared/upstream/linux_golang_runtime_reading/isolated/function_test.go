//go:build linux && (amd64 || arm64)

package runtime

import (
	"testing"
	"time"
)

func TestUsleep(t *testing.T) {
	usleep(0)
	for _, usec := range []uint32{100, 1000} {
		want := time.Duration(usec) * time.Microsecond
		var elapsed time.Duration
		// Signals may interrupt an individual system call.
		for attempt := 0; attempt < 5; attempt++ {
			start := time.Now()
			usleep(usec)
			elapsed = time.Since(start)
			if elapsed >= want {
				break
			}
		}
		if elapsed < want {
			t.Fatalf("all calls to usleep(%d) returned early, last duration %v", usec, elapsed)
		}
	}
}

func BenchmarkUsleep(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		usleep(100)
	}
}
