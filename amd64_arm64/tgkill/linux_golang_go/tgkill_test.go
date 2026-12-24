package runtime

import (
	"os"
	"testing"
)

// Reference: raw tgkill(2). sig 0 performs an existence check without
// delivering a signal; own tgid/tid is a no-op.
func TestTgkill(t *testing.T) {
	pid := os.Getpid()
	tgkill(pid, pid, 0)
	if os.Getpid() != pid {
		t.Fatal("process state changed after tgkill with sig 0")
	}
}

func BenchmarkTgkill(b *testing.B) {
	pid := os.Getpid()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tgkill(pid, pid, 0)
	}
}
