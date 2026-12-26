//go:build amd64 && !appengine
// +build amd64,!appengine

package roaring

//go:noescape
func _popcntMaskSliceAVX2(s, m []uint64) uint64
