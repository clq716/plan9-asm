//go:build amd64 && !appengine
// +build amd64,!appengine

package roaring

//go:noescape
func fillArrayANDNOTVector(container []uint16, bitmap1, bitmap2 []uint64) bool
