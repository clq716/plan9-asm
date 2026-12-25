package parquet

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon", Fn: dictionaryBoundsFloat32}}

// TestPortBadIndex checks how the assembly reports a bad index to the wrapper.
func TestPortBadIndex(t *testing.T) {
	dict := golden.Buf[portElem](1)
	dict[0] = 7
	for n := 1; n < 40; n++ {
		indexes := golden.Buf[int32](n)
		clear(indexes)
		for at := range indexes {
			indexes[at] = 1
			if min, max := dictionaryMinMaxFloat32(dict, indexes); min != 1 || max != 0 {
				t.Fatalf("n=%d bad index at %d: got %v %v want 1 0", n, at, min, max)
			}
			indexes[at] = 0
		}
	}
}
