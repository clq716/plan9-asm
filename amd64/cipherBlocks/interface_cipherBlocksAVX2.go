//go:build !purego

package ws

//go:noescape
func cipherBlocksAVX2(p []byte, key uint32)
