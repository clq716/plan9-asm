package mem

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon", Need: "asimd", Fn: Copy}}

// TestPortForward checks an overlap with dst before src, which a forward copy allows.
func TestPortForward(t *testing.T) {
	for n := 0; n < 300; n++ {
		for _, gap := range []int{1, 15, 16, 31, 33, 64, 65, 200} {
			x := make([]byte, n+gap)
			for i := range x {
				x[i] = byte(i*7 + i>>8)
			}
			want := append([]byte(nil), x[gap:]...)
			if got := Copy(x[:n], x[gap:]); got != n || string(x[:n]) != string(want) {
				t.Fatalf("n=%d gap=%d: wrong result", n, gap)
			}
		}
	}
}
