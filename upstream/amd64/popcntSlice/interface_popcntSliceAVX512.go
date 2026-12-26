//go:build amd64 && !appengine
// +build amd64,!appengine

package roaring

//go:noescape
func popcntSliceAVX512(s []uint64) uint64
