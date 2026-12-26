package subtle

import "testing"

func TestXorBytes(t *testing.T) {
	// n=0 would run the 16B loop out of bounds (caller guarantees n >= 1)
	for _, n := range []int{1, 5, 13, 16, 32, 48, 100, 4096} {
		a := make([]byte, n+32)
		bb := make([]byte, n+32)
		dst := make([]byte, n+32)
		for i := range a {
			a[i] = byte(i * 7 % 256)
			bb[i] = byte(i * 31 % 256)
		}
		xorBytes(&dst[16], &a[16], &bb[16], n)
		for i := 0; i < n; i++ {
			if dst[16+i] != a[16+i]^bb[16+i] {
				t.Fatalf("n=%d: dst[%d] = %d, want %d", n, i, dst[16+i], a[16+i]^bb[16+i])
			}
		}
		for i := 0; i < 16; i++ {
			if dst[i] != 0 {
				t.Fatalf("n=%d: sentinel dst[%d] clobbered", n, i)
			}
		}
	}
	// xor with itself is zero
	dst := make([]byte, 64)
	xorBytes(&dst[0], &dst[0], &dst[0], 64)
	for i := range dst {
		if dst[i] != 0 {
			t.Fatalf("self-xor nonzero at %d", i)
		}
	}
}

func BenchmarkXorBytes(b *testing.B) {
	a := make([]byte, 4096)
	bb := make([]byte, 4096)
	dst := make([]byte, 4096)
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		xorBytes(&dst[0], &a[0], &bb[0], 4096)
	}
}