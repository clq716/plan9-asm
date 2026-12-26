//go:build linux && (amd64 || arm64)

package runtime

import (
	"testing"
	"time"
)

func TestUsleep(t *testing.T) {

	for attempt := 0; attempt < 5; attempt++ {
		start := time.Now()
		usleep(100)
		if time.Since(start) >= 100*time.Microsecond {
			return
		}
	}
	t.Fatal("all sleeps returned early")
}

func BenchmarkUsleep(b *testing.B) {

	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		usleep(100)
	}
}
