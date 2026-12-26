//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func blockBitWidthsInt32AVX2(bitWidths *[numMiniBlocks]byte, block *[blockSize]int32)
