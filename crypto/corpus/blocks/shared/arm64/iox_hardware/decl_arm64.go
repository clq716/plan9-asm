package hardware

// blocksNEON XORs in with the ChaCha20 keystream and writes the len(in) bytes to
// out. The state s holds the key in words 4-11, a 64-bit block counter in words
// 12-13 and the nonce in words 14-15; the constants are built in and words 0-3
// are ignored. The counter is advanced by the number of blocks, a partial one
// included. Any length is valid. len(out) is not checked. out may overlap in if it
// starts at or before it, on amd64 only at the same place. Any other overlap may give
// wrong results. No alignment is needed.
//
//go:noescape
func blocksNEON(s *[16]uint32, in, out []byte)
