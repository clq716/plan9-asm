package deflate

// histogram holds the Huffman codes, first bit lowest, with their lengths in
// bits 24 to 31.
type histogram struct {
	distanceCodes [31]uint32
	literalCodes  [256 + 1 + (258 - 3 + 1)]uint32 // lit[0,255] | eob[256] | len[3,258]
}

// BitBuf is a bit stream: output[:idx] and the lowest bitLen bits of bits.
type BitBuf struct {
	output []byte
	idx    int
	bits   uint64
	bitLen int
}

// encodeHuffmansArchV4 appends the literal codes of input to buf in groups of 16
// bytes and returns the number of bytes done. It stops if fewer than 56 bytes are
// free before a group, or fewer than 32 bytes are left after one, and does nothing
// with len(input) <= 32 or len(buf.output) <= 56.
//
// buf.bitLen must be below 8 and the other bits of buf.bits zero. A code may have
// 0 to 24 bits. output[idx:] may be overwritten beyond the new idx.
//
//go:noescape
func encodeHuffmansArchV4(hist *histogram, input []byte, buf *BitBuf) int
