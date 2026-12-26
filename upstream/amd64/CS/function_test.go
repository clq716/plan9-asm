//go:build amd64

package sys

import "testing"

// On Linux x86-64 the user code segment is GDT entry 6 with RPL 3
// (GDT_ENTRY_DEFAULT_USER_CS << 3 | 3), so CS() must return 0x33. MOVW
// zero-extends, so no bit above bit 15 can be set.
func TestCS(t *testing.T) {
	const want = 0x33
	got := CS()
	if got != want {
		t.Errorf("CS() = %#x, want %#x", got, uintptr(want))
	}
	if got&3 != 3 {
		t.Errorf("CS() = %#x: RPL is not 3", got)
	}
	if again := CS(); again != got {
		t.Errorf("CS() = %#x on the second call, %#x on the first", again, got)
	}
}

var csSink uintptr

func BenchmarkCS(b *testing.B) {
	for i := 0; i < b.N; i++ {
		csSink = CS()
	}
}
