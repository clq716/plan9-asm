//go:build amd64

package sys

import "testing"

// PUSHFQ returns RFLAGS. The bits checked here have fixed values in a Go
// process on Linux x86-64: bit 1 is reserved and always set, IF (bit 9) is set
// because user code runs with interrupts enabled, DF (bit 10) is clear as the
// Go ABI requires, IOPL (bits 12-13) is 0 at CPL 3, and VM (bit 17) is 0 in
// long mode. The arithmetic status bits (CF, PF, AF, ZF, SF, OF) and NT/AC/ID
// are not checked.
const (
	flagsMask = 1<<1 | 1<<9 | 1<<10 | 3<<12 | 1<<17
	flagsWant = 1<<1 | 1<<9
)

func TestFlags(t *testing.T) {
	got := Flags()
	if got&flagsMask != flagsWant {
		t.Errorf("Flags() = %#x: masked bits = %#x, want %#x", got, got&flagsMask, uintptr(flagsWant))
	}
	if got>>32 != 0 {
		t.Errorf("Flags() = %#x: PUSHFQ/POPQ must yield a 32-bit value", got)
	}
	if again := Flags(); again&flagsMask != got&flagsMask {
		t.Errorf("Flags() = %#x on the second call, %#x on the first", again, got)
	}
}

var flagsSink uintptr

func BenchmarkFlags(b *testing.B) {
	for i := 0; i < b.N; i++ {
		flagsSink = Flags()
	}
}
