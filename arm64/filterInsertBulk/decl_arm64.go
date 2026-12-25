package bloom

// Word is one of the eight words of a block.
type Word uint32

// Block is a block of a split block Bloom filter (Parquet format).
type Block [8]Word

// filterInsertBulk does for every value v of x what filterInsert does: it sets the
// bit uint32(v)*salt[i]>>27 of every word i of the block with index
// (v>>32)*len(f)>>32. f must not be empty unless x is, which is not checked, and
// x must not overlap f. Blocks are not updated atomically.
//
//go:noescape
func filterInsertBulk(f []Block, x []uint64)
