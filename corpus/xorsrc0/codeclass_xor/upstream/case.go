package xor

import "testing"

import "unsafe"

// The second source is a 16-byte memory operand of XORPD.
func aligned(n int) []byte {
	d := make([]byte, n+16)
	k := int(-uintptr(unsafe.Pointer(&d[0])) & 15)
	return d[k : k+n : k+n]
}
func Check(t *testing.T) {
	for n := 0; n <= 257; n++ {
		x, y, out := aligned(n), aligned(n), aligned(n+16)
		for i := range out {
			out[i] = 0xab
		}
		for i := range x {
			x[i], y[i] = byte(97*i+3), byte(i*i+7)
		}
		xorSrc0(out[:n:n], x, y)
		for i, g := range out {
			want := byte(0xab)
			if i < n {
				want = byte(97*i+3) ^ byte(i*i+7)
			}
			if g != want {
				t.Fatalf("n=%d i=%d got=%d want=%d", n, i, g, want)
			}
		}
	}
}
func Measure(b *testing.B) {
	x, y, dst := aligned(4096), aligned(4096), aligned(4096)
	for i := range x {
		x[i] = byte(i)
		y[i] = byte(i * i)
	}
	b.SetBytes(int64(len(dst)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		xorSrc0(dst, x, y)
	}
}
