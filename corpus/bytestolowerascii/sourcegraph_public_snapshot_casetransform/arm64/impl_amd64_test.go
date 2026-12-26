//go:build plan9_record

package casetransform

import (
	"testing"

	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "sse2", Fn: BytesToLowerASCII}}

// TestPortUpstreamDefect shows that the original processes max(len(dst), len(src))
// bytes, although its comment says that it uses the smaller length: the branch
// after the comparison is inverted.
func TestPortUpstreamDefect(t *testing.T) {
	for _, n := range [][2]int{{3, 5}, {5, 3}, {20, 40}, {40, 20}} {
		dst, src := make([]byte, 64), make([]byte, 64)
		for i := range src {
			src[i] = 'X'
		}
		BytesToLowerASCII(dst[:n[0]], src[:n[1]])
		written := 0
		for written < 64 && dst[written] == 'x' {
			written++
		}
		if written != max(n[0], n[1]) {
			t.Errorf("len(dst)=%d len(src)=%d: %d bytes written", n[0], n[1], written)
		}
	}
}
