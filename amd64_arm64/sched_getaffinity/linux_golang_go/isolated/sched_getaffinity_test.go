package runtime

import "testing"

// Reference: raw sched_getaffinity(2): pid 0 = calling thread; returns the
// number of bytes written to the cpuset mask, negative on error.
func TestSchedGetaffinity(t *testing.T) {
	var buf [1024]byte
	n := sched_getaffinity(0, 1024, &buf[0])
	if n <= 0 {
		t.Fatalf("sched_getaffinity(0,...) = %d, want > 0", n)
	}
	any := false
	for _, b := range buf[:n] {
		if b != 0 {
			any = true
		}
	}
	if !any {
		t.Fatal("cpuset mask is all zero")
	}
	if got := sched_getaffinity(^uintptr(0), 64, &buf[0]); got >= 0 {
		t.Fatalf("sched_getaffinity(^uintptr(0),...) = %d, want negative", got)
	}
}

func BenchmarkSchedGetaffinity(b *testing.B) {
	var buf [1024]byte
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sched_getaffinity(0, 1024, &buf[0])
	}
}
