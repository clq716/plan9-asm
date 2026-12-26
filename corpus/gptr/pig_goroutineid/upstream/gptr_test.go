package goroutineid

import "testing"

// Reference: reads the goroutine pointer from TLS. Two calls in the same
// goroutine return the same non-zero value.
func TestGptr(t *testing.T) {
	p1 := gptr()
	if p1 == 0 {
		t.Fatal("gptr() = 0, want the goroutine pointer")
	}
	p2 := gptr()
	if p1 != p2 {
		t.Fatalf("gptr() unstable: %d vs %d", p1, p2)
	}
}

func BenchmarkGptr(b *testing.B) {
	for i := 0; i < b.N; i++ {
		gptr()
	}
}
