package kcp

// xorbkd xors every 32-bit word of x with the original value of the word before
// it, in place; the first word stays as it is. It undoes the forward version of
// the KCP header scrambling.
//
// Any length is valid. If it is not a multiple of 4, the last bytes are treated
// like the plain Go loop x[i] ^= x[i-4] does; the amd64 original needs a multiple
// of 4 and at least 8. The main loop is NEON, the tail needs SVE.
//
//go:noescape
func xorbkd(x []byte)
