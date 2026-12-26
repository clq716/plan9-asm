// +build !appengine
// +build gc
// +build !purego

package xxhash

func writeBlocks(x *xxh, b []byte) []byte
