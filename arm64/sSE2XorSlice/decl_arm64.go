package reedsolomon

// neonXorSlice stores in[i] ^ out[i] in out[i] for all i < len(in) &^ 15. The last
// len(in) % 16 bytes are left to the caller. Any length is valid; out must have at
// least len(in) &^ 15 bytes, this is not checked. out may overlap in if it starts at or
// before it. Any other overlap may give wrong results.
//
//go:noescape
func neonXorSlice(in, out []byte)
