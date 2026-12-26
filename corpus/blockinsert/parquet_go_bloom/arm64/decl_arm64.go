package bloom

// Word is one of the eight words of a block.
type Word uint32

// Block is a block of a split block Bloom filter (Parquet format).
type Block [8]Word

// blockInsert sets the bit x*salt[i]>>27 (product modulo 2^32) of every b[i]. It
// rewrites the 32 bytes of b with a plain load and store, not atomically.
//
//go:noescape
func blockInsert(b *Block, x uint32)
