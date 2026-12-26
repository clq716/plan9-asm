package bloom

// Word is one of the eight words of a block.
type Word uint32

// Block is a block of a split block Bloom filter (Parquet format).
type Block [8]Word

// blockCheck reports whether for every i the bit x*salt[i]>>27 (product modulo
// 2^32) of b[i] is set. It reads the 32 bytes of b, which need no alignment
// beyond that of uint32.
//
//go:noescape
func blockCheck(b *Block, x uint32) bool
