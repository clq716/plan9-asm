package compress_sse41

// Compress runs the seven-round BLAKE3 compression function on the chaining
// value chain and the message words block (host byte order). out gets the
// complete 64-byte output: v[0:8]^v[8:16], which is the next chaining value,
// followed by v[8:16]^chain.
//
// out may be the same memory as block or start at chain; all input is read
// before out is written. The pointers need no particular alignment beyond that
// of their types.
//
//go:noescape
func Compress(chain *[8]uint32, block *[16]uint32, counter uint64, blen uint32, flags uint32, out *[16]uint32)
