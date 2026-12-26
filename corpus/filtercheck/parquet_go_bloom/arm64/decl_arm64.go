package bloom

// Word is one of the eight words of a block.
type Word uint32

// Block is a block of a split block Bloom filter (Parquet format).
type Block [8]Word

// filterCheck reports whether the block with index (x>>32)*len(f)>>32 has the bit
// uint32(x)*salt[i]>>27 of every word i set. f must not be empty, which is not checked.
//
//go:noescape
func filterCheck(f []Block, x uint64) bool
