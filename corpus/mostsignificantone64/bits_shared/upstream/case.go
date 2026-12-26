package bits

import (
	"testing"
)

func reference(x uint64) int {
	if x == 0 {
		return 64
	}
	zeros := 0
	for v := x; v&1 == 0; v >>= 1 {
		zeros++
	}
	width := 0
	for v := x; v != 0; v >>= 1 {
		width++
	}
	return width - 1
}

func Check(t *testing.T) {
	t.Helper()

	for i := uint(0); i <= 64; i++ {
		for _, x := range []uint64{1 << i, 1<<i - 1, ^(uint64(1) << i)} {
			if got, want := int(MostSignificantOne64(x)), reference(x); got != want {
				t.Fatalf("0x%x got %d want %d", x, got, want)
			}
		}
	}

}

func Measure(b *testing.B) {
	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		MostSignificantOne64(uint64(i))
	}
}
