//go:build plan9_record

package asmpkg

import (
	"testing"

	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "avx", Need: "avx", Fn: CopySlice_AVX2},
}

// TestPortOverrun shows why only multiples of 32 are recorded: the original
// writes len(src) rounded up to 32, at least 32 bytes, beyond both slices.
func TestPortOverrun(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for n := 0; n <= 100; n++ {
			dst, src := make([]byte, 200), make([]byte, 200)
			for i := range src {
				src[i] = byte(i + 1)
			}
			im.Fn(dst[:n], src[:n], n)
			written := 0
			for written < len(dst) && dst[written] == src[written] {
				written++
			}
			if want := max(32, (n+31)/32*32); written != want {
				t.Fatalf("n=%d: %d bytes written, expected %d", n, written, want)
			}
		}
	})
}
