//go:build (amd64 || arm64) && gc && !purego && !noasm

package xxhash

//go:noescape
func writeBlocks(s *Digest, b []byte) int
