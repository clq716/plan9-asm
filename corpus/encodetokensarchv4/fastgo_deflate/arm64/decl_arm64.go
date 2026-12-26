package deflate

// histogram holds the Huffman codes, first bit lowest, with their lengths in
// bits 24 to 31. Distance codes have up to 16 bits and the number of extra bits
// in bits 16 to 23. Length codes include their extra bits. encodeTokensArchV4
// relies on literalCodes following distanceCodes directly.
type histogram struct {
	distanceCodes [31]uint32
	literalCodes  [513]uint32
}

// token has the index of the literal or length code in bits 0 to 9, that of
// the distance code in bits 10 to 18 and the extra bits of the distance above.
// Index 30 stands for no distance, 31+c for a second literal c.
type token uint32

// BitBuf is a bit stream: output[:idx] and the lowest bitLen bits of bits.
type BitBuf struct {
	output []byte
	idx    int
	bits   uint64
	bitLen int
}

// encodeTokensArchV4 appends the codes of tokens to buf in groups of 16 and returns
// the number of tokens done. It stops if fewer than 56 bytes are free before a
// group, or fewer than 32 tokens are left after one, and does nothing with
// len(tokens) <= 32 or len(buf.output) <= 56. If the tokens of a group turn out not to
// fit, it stops in front of the first that does not.
//
// buf.bitLen must be below 8 and the other bits of buf.bits zero, a token may
// have 0 to 56 bits. output[idx:] may be overwritten beyond the new idx. The
// CPU must have the dot product instructions (FEAT_DotProd).
//
//go:noescape
func encodeTokensArchV4(hist *histogram, tokens []token, buf *BitBuf) int
