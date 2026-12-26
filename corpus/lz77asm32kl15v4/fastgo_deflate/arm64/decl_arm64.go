package deflate

type histogram struct {
	distanceCodes [31]uint32
	literalCodes  [513]uint32
}

type level2context struct {
	table       [1 << 15]uint16
	hist        histogram
	windowLevel int
}

type token uint32

// lz77Asm32kL15V4 turns input[offset:] into tokens with a greedy LZ77 match
// finder (window 32 KB, 32768 table entries), appends them to tokens, counts the
// symbols in base.hist and returns the new offset and the extended slice. It
// stops when fewer than 16 bytes are left or len(tokens) exceeds maxToken; the
// caller encodes the rest.
//
// input[offset] has the position processed in the stream (modulo 65536 in
// base.table), and offset must be at least min(processed, 32768). processed = 0
// starts a stream and needs a zeroed table. cap(tokens) must be at least
// maxToken+2 and len(tokens)+1; it is not checked. Table, histogram, tokens and
// offset are exactly those of the amd64 function. Nothing outside input is
// read. It needs a CPU with SVE and the CRC32 instructions.
func lz77Asm32kL15V4(base *level2context, input []byte, processed int, offset int, tokens []token, maxToken int) (nOffset int, ntokens []token)
