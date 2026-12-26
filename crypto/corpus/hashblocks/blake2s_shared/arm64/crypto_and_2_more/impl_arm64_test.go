package blake2s

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: hashBlocks}}

// The amd64 loop runs past the end of an empty slice, so this is not recorded.
func TestPortEmpty(t *testing.T) {
	h, c := refIV, [2]uint32{1, 2}
	hashBlocks(&h, &c, 0xffffffff, golden.Place[byte](1, 0))
	if h != refIV || c != [2]uint32{1, 2} {
		t.Fatalf("no blocks: h=%08x c=%08x changed", h, c)
	}
}
