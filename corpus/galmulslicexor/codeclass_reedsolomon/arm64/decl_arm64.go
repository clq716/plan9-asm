package reedsolomon

// galMulNEONXor computes out[i] ^= low[in[i]&15] ^ high[in[i]>>4], the product with a
// constant of GF(2^8), for the first len(in)&^15 bytes; the caller finishes the rest
// from that offset. low and high must hold 16 bytes and out must not be shorter than in
// rounded down. out may overlap in if it starts at or before it. Any other overlap may
// give wrong results.
//
//go:noescape
func galMulNEONXor(low, high, in, out []byte)
