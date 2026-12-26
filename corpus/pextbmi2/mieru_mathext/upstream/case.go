package mathext

import (
	"testing"
)

func reference(x, mask uint64) uint64 {
	var out uint64
	low := uint64(1)
	for bit := uint64(1); bit != 0; bit <<= 1 {
		if mask&bit == 0 {
			continue
		}
		if x&bit != 0 {
			out |= low
		}
		low <<= 1
	}
	return out
}

func Check(t *testing.T) {
	t.Helper()

	for _, x := range []uint64{0, 1, 0xabcd, 0xffffeeee00001111, ^uint64(0)} {
		for _, mask := range []uint64{0, 1, 0xff, 1 << 63, 0x11111111, ^uint64(0)} {
			if got, want := pextBMI2(x, mask), reference(x, mask); got != want {
				t.Fatalf("x=%x mask=%x got %x want %x", x, mask, got, want)
			}
		}
	}
}

func Measure(b *testing.B) {
	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pextBMI2(uint64(i), 0x3333333333333333)
	}
}
