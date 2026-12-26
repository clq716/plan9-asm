//go:build amd64 && !appengine
// +build amd64,!appengine

package roaring

//go:noescape
func orCardSliceAVX512(dst, a, b []uint64) uint64
