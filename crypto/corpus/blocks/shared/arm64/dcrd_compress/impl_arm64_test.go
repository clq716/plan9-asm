package compress

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: blocks}}

// The amd64 loop runs past the end of a message without a whole block, so this
// is not recorded.
func TestPortShort(t *testing.T) {
	for i, n := range []int{0, 1, 63} {
		s := State{CV: [8]uint32{1, 2, 3, 4, 5, 6, 7, 8}, S: [4]uint32{9, 10, 11, 12}}
		want := s
		blocks(&s, golden.Place[byte](i, n), 512)
		if s != want {
			t.Fatalf("%d bytes: state changed to %08x", n, s)
		}
	}
}
