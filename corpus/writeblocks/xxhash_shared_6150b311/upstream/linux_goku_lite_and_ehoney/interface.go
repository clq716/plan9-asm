// +build !appengine
// +build gc
// +build !purego

package xxhash

//go:noescape
func writeBlocks(d *Digest, b []byte) int
