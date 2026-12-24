//go:build amd64 && !appengine
// +build amd64,!appengine

package roaring

// fillLeastSignificant16bitsVectorUnchecked is fillLeastSignificant16bitsVector
// without the bounds check, for callers that guarantee len(x)-pos >= 64*len(bitmap).
//
//go:noescape
func fillLeastSignificant16bitsVectorUnchecked(bitmap []uint64, x []uint32, pos int, mask uint32) int
