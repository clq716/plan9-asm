package goasm

import "testing"

// ReadX15 returns the low 64 bits of X15. X15 is the fixed zero register of the
// Go register ABI on amd64 (cmd/compile/abi-internal.md: "X15 | Zero value"),
// and the upstream testprogcgo callback panics on any non-zero value.
func TestReadX15(t *testing.T) {
	if got := ReadX15(); got != 0 {
		t.Fatalf("ReadX15() = %#x, want 0 (X15 is the ABI zero register)", got)
	}
	for i := 0; i < 1000; i++ {
		if got := ReadX15(); got != 0 {
			t.Fatalf("ReadX15() call %d = %#x, want 0", i, got)
		}
	}
}

var x15Sink uint64

func BenchmarkReadX15(b *testing.B) {
	for i := 0; i < b.N; i++ {
		x15Sink = ReadX15()
	}
}
