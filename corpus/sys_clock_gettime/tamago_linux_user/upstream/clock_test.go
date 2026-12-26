//go:build amd64 || arm64

// Test of sys_clock_gettime(): CLOCK_REALTIME nanoseconds. Expectations:
// monotonic across successive calls and within 1s of time.Now().
package linux_user

import (
	"testing"
	"time"
)

func TestSysClockGettime(t *testing.T) {
	a := sys_clock_gettime()
	b := sys_clock_gettime()
	if b < a {
		t.Fatalf("not monotonic: %d then %d", a, b)
	}
	now := time.Now().UnixNano()
	if a-now > 1000000000 || now-a > 1000000000 {
		t.Fatalf("clock skew > 1s: kernel %d, stdlib %d", a, now)
	}
}

func BenchmarkSysClockGettime(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sys_clock_gettime()
	}
}
