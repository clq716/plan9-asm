package parquet

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "arm64", Fn: dictionaryBoundsBE128}}

// TestPortEmpty passes an empty index slice that is not nil; amd64 reads out of
// bounds there.
func TestPortEmpty(t *testing.T) {
	min, max, err := dictionaryBoundsBE128(golden.Buf[[16]byte](3), golden.Buf[int32](0))
	if min != nil || max != nil || err != 0 {
		t.Fatalf("got %v %v %v", min, max, err)
	}
}
