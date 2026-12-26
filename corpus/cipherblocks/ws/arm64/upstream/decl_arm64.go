// Origin: gobwas/ws, cipher_arm64.go (MIT).

// Package upstream holds the arm64 kernel of github.com/gobwas/ws (MIT) for
// comparison.
package upstream

// CipherBlocks xors key into every 32-bit word of p; len(p) is a multiple of 16.
//
//go:noescape
func CipherBlocks(p []byte, key uint32)
