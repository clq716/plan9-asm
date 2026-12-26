//go:build amd64 && !appengine
// +build amd64,!appengine

package roaring

//go:noescape
func fillArrayVector(bitmap []uint64, container []uint16) bool
