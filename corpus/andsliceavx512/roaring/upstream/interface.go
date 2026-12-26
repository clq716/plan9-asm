//go:build amd64 && !appengine
// +build amd64,!appengine

package roaring

//go:noescape
func andSliceAVX512(dst, a, b []uint64)
