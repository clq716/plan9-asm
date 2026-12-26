package delta

const (
	blockSize     = 128
	numMiniBlocks = 4
)

// blockBitWidthsInt32NEON stores in bitWidths[g] the bit length of the largest
// of the 32 values block[32*g:32*g+32] read as unsigned: 0 when all are zero,
// 32 when any is negative. It writes exactly 4 bytes; neither pointer needs
// more than its natural alignment.
//
//go:noescape
func blockBitWidthsInt32NEON(bitWidths *[numMiniBlocks]byte, block *[blockSize]int32)
