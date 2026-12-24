//go:build amd64 && !appengine
// +build amd64,!appengine

package roaring

//go:noescape
func _popcntXorSliceAVX2(s, m []uint64) uint64
