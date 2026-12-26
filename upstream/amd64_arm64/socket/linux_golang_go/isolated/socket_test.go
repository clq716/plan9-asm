package runtime

import "testing"

// Reference: raw socket(2): AF_INET=2 SOCK_STREAM=1 -> fd >= 0; invalid
// domain (200) -> negative errno.
func TestSocket(t *testing.T) {
	fd := socket(2, 1, 0)
	if fd < 0 {
		t.Fatalf("socket(AF_INET, SOCK_STREAM, 0) = %d, want >= 0", fd)
	}
	bad := socket(200, 1, 0)
	if bad >= 0 {
		t.Fatalf("socket(domain=200) = %d, want negative", bad)
	}
}

func BenchmarkSocket(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		socket(2, 1, 0)
	}
}
