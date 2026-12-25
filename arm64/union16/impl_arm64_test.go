package sortedset

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: union16}}

// TestEmpty is not recorded: the original reads 16 bytes of an empty input.
func TestEmpty(t *testing.T) {
	item := golden.Buf[byte](16)
	for _, in := range [][2][]byte{{nil, item}, {item, nil}, {nil, nil}} {
		if i, j, k := union16(nil, in[0], in[1]); i|j|k != 0 {
			t.Fatal("empty input gives a result")
		}
	}
}
