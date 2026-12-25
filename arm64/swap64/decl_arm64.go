package bswap

// swap64 reverses the byte order of every 8-byte group of b in place. b needs no
// alignment. len(b) should be a multiple of 8; an incomplete last group is left
// unchanged (the amd64 version reads and writes past b in that case).
// The main loop is NEON, the tail needs SVE.
//
//go:noescape
func swap64(b []byte)
