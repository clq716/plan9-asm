package hash_avx2

// HashFNEON hashes eight 1024-byte BLAKE3 chunks at once. Chunk i has the
// number counter+i and starts from key. The flag CHUNK_START (1) is added for
// its first block and CHUNK_END (2) for its last, and word j of its chaining
// value goes to out[8*j+i].
//
// length is the number of valid message bytes, at most 8192. It does not limit
// what is read: input must be 8192 readable bytes. chain gets the chaining value
// that chunk (length-1)/1024 has before the block of the last valid byte. Only
// the lanes of out below length/1024 are chunk hashes; the others are what the
// amd64 version leaves there: all 16 blocks run, or with length <= 1024 only the
// blocks up to the last valid byte. length 0 is treated like 1.
//
// out is written last and may overlap input and key. The pointers need no
// particular alignment beyond that of their types.
//
//go:noescape
func HashFNEON(input *[8192]byte, length, counter uint64, flags uint32, key *[8]uint32, out *[64]uint32, chain *[8]uint32)
