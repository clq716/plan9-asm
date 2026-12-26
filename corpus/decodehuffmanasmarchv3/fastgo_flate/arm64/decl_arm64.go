package flate

const (
	copySize   = 16
	copyLenMax = 258
	// outBufferSlop is the room that decodeHuffmanAsmArchV3 needs behind output.
	outBufferSlop = copySize + copyLenMax
)

// smallHuffCodeTable decodes distance codes, up to 10 bits at once.
//
// Short entries: bits 0-4 symbol, 5-8 number of extra bits, 11-15 code length;
// for the reserved symbols 30 and 31 only the code length in bits 0-3. If bit 10
// is set, bits 0-8 are an index into LongCodeLookup, to which the next bits
// are added, and bits 11-15 the length of the longest code there. Long entries
// have the code length in bits 10-15. A code length of 0 is invalid.
type smallHuffCodeTable struct {
	ShortCodeLookup [1 << 10]uint16
	LongCodeLookup  [80]uint16
}

// largeHuffCodeTable decodes literals and lengths, up to 12 bits at once. A
// length n is the symbol 254+n, its extra bits count as part of the code.
//
// Short entries: bits 0-24 one to three symbols of 8 bits, the last one may
// have 9 or 10, 26-27 their number, 28-31 the length of all codes. If bit 25
// is set, bits 0-24 are an index into longCodeLookup and bits 26-31 the length
// of the longest code there. Long entries: bits 0-9 symbol, 10-15 code length.
type largeHuffCodeTable struct {
	shortCodeLookup [1 << 12]uint32
	longCodeLookup  [1264]uint16
}

// inflate is the beginning of the state of the decoder.
type inflate struct {
	input   []byte
	bits    uint64
	bitsLen int32

	writeOverflowLits    int32
	writeOverflowLen     int32
	copyOverflowLength   int32
	copyOverflowDistance int32

	litLenTable largeHuffCodeTable
	distTable   smallHuffCodeTable
}

// decodeHuffmanAsmArchV3 decodes the symbols of a deflate block to output[offset:].
// It returns the new length of the output and in errno
//
//	0 after the end of the block
//	1 if less than eight bytes of input are left
//	2 if more than len(output) bytes have been written
//	-2 for an invalid code
//	-1-d if the distance d reaches back behind the start of output; written
//	then includes the match, which has not been copied
//
// and updates input, bits and bitsLen; bits may contain valid bits above bitsLen.
// Nothing is decoded if input has less than 8+(64-bitsLen)/8 bytes; 16 are
// always enough. Behind len(output) another outBufferSlop bytes must be writable,
// and up to 16 bytes behind written may be overwritten.
//
//go:noescape
func decodeHuffmanAsmArchV3(state *inflate, output []byte, offset int) (written int, errno int)
