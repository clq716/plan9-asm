package hosttid

import (
	"os"
	"testing"
)

// Reference: reads getg().m.procid from TLS. For the main goroutine's M,
// procid equals the process pid (os.Getpid).
func TestCurrent(t *testing.T) {
	got := Current()
	if got == 0 {
		t.Fatal("Current() = 0")
	}
	if pid := os.Getpid(); got != uint64(pid) {
		t.Fatalf("Current() = %d, want %d (os.Getpid)", got, pid)
	}
}

func BenchmarkCurrent(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Current()
	}
}
