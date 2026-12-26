package chacha20

// blocksNEON XORs nrBlocks blocks of 64 bytes at inp with the ChaCha20 keystream
// and writes them to outp. The 16 words at x are the state: constants, key, a
// 64-bit block counter in words 12-13 and the nonce. The counter is advanced by
// nrBlocks. nrBlocks may be 0; inp and outp are then not accessed. outp may overlap
// inp if it starts at or before it. Any other overlap may give wrong results. No
// alignment is needed.
//
//go:noescape
func blocksNEON(x *uint32, inp, outp *byte, nrBlocks uint)
