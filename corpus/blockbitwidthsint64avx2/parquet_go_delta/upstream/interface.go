//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func blockBitWidthsInt64AVX2(bitWidths *[numMiniBlocks]byte, block *[blockSize]int64)
