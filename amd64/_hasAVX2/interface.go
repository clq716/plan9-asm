//go:build amd64 && !appengine
// +build amd64,!appengine

package roaring

//go:noescape
func _hasAVX2() bool
