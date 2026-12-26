package bloom

// Word is one of the eight words of a block.
type Word uint32

// Block is a block of a split block Bloom filter (Parquet format).
type Block [8]Word

// filterInsert sets the bit uint32(x)*salt[i]>>27 of every word i of the block
// with index (x>>32)*len(f)>>32. f must not be empty, which is not checked. The
// block is rewritten with a plain load and store, not atomically.
//
//go:noescape
func filterInsert(f []Block, x uint64)
