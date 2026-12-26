package hash_avx2

// HashPNEON computes eight BLAKE3 parent nodes at once. Word j of parent i has
// its left child in left[8*j+i] and its right child in right[8*j+i], and the
// chaining value goes to out[8*j+i]. key is the chaining value every
// compression starts from; of flags only the low eight bits are used, as on
// amd64 (BLAKE3 defines no others).
//
// n is ignored: all eight lanes are computed and stored, whatever it is. out may
// overlap left and right, because it is written last. The pointers need no
// particular alignment beyond that of their types.
//
//go:noescape
func HashPNEON(left, right *[64]uint32, flags uint32, key *[8]uint32, out *[64]uint32, n int)
