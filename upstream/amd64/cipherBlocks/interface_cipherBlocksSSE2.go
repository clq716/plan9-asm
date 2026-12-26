//go:build !purego

package ws

//go:noescape
func cipherBlocksSSE2(p []byte, key uint32)
