package goid

import "testing"

// Reference: reads g.goid from TLS at offset GOID_OFFSET. The main
// goroutine has goid == 1. Calls within the same goroutine are consistent.
func TestGoid(t *testing.T) {
	g1 := goid()
	if g1 <= 0 {
		t.Fatalf("goid() = %d, want > 0", g1)
	}
	g2 := goid()
	if g1 != g2 {
		t.Fatalf("goid() unstable: %d vs %d", g1, g2)
	}
}

func BenchmarkGoid(b *testing.B) {
	for i := 0; i < b.N; i++ {
		goid()
	}
}
