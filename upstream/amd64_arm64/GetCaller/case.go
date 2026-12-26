package pc

import "testing"

//go:noinline
func sample() uintptr { return GetCaller() }
func Check(t *testing.T) {
	var prev uintptr
	for i := 0; i < 32; i++ {
		cur := sample()
		if cur == 0 || (i > 0 && prev != cur) {
			t.Fatalf("unexpected caller PC %#x after %#x", cur, prev)
		}
		prev = cur
	}
}
func Measure(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sample()
	}
}
