package kcp

// xorfwd xors every 32-bit word of x with the new value of the word before it, in
// place, so that word i becomes the xor of the words 0 to i. It is the inverse of
// the backward version of the KCP header scrambling.
//
// Any length is valid. If it is not a multiple of 4, the last bytes are treated
// like the plain Go loop x[i] ^= x[i-4] does; the amd64 original needs a multiple
// of 4 and at least 8. The main loop is NEON, the tail needs SVE.
//
//go:noescape
func xorfwd(x []byte)
