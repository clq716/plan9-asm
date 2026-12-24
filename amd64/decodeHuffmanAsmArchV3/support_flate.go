//go:build amd64 && !noasmtest

// Test-support definitions for the Intel fastgo DEFLATE Huffman decoder under
// test. Type layouts and the RFC 1951 lookup table are taken verbatim from the
// upstream intel/fastgo version recorded in testdata/sources.json (inflate.go,
// huffcode.go, header.go, inflate_table.go).
package flate

const (
	phaseNewBlock = iota
	phaseDecodingHeader
	phaseLitBlock
	phaseHeaderDecoded
	phaseStreamEnd
	phaseFinish
)

const (
	codeLenCodes     = 19
	huffLen          = 19
	maxLitLenSym     = 512
	litLenElems      = 514
	maxLitLenCodeLen = 21
	maxLitLenCount   = (maxLitLenCodeLen + 2)
	distLen          = 30
	maxHuffTreeDepth = 15
	litLen           = 257 + 29
	litSymbolsSize   = 257

	copySize       = 16
	copyLenMax     = 258
	outBufferSlop  = copySize + copyLenMax
	inBufferSlop   = 8 * 3
)

type huffCode struct {
	codeAndLength uint32
}

type smallHuffCodeTable struct {
	ShortCodeLookup [1 << (10)]uint16
	LongCodeLookup  [80]uint16
}

type largeHuffCodeTable struct {
	shortCodeLookup [1 << (12)]uint32
	longCodeLookup  [1264]uint16
}

type dynamicHeaderReader struct {
	litAndDistHuff [litLenElems]huffCode
	clcTable       smallHuffCodeTable
	codeList       [litLenElems + 2]uint32
	litCount       [maxLitLenCount]uint16
	distCount      [maxHuffTreeDepth + 1]uint16
	litExpandCount [maxLitLenCount]uint16
	nextCode       [maxHuffTreeDepth + 1]uint32
	lenHuffCodes   [litLen - litSymbolsSize]huffCode
}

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

	phase          int32
	bfinal         uint32
	litBlockLength int

	headerBuffered int16
	headerBuffer   [328]uint8
	dynHdr         dynamicHeaderReader

	roffset int64
}

type rfc1951Tables struct {
	DistExtraBitCount [32]uint8
	DistStart         [32]uint16
	LenExtraBitCount  [32]uint8
	LenStart          [32]uint16
}

// RFC 1951 page 11 tables, copied from upstream inflate_table.go.
var rfcLookupTable = rfc1951Tables{
	DistExtraBitCount: [32]uint8{
		0x00, 0x00, 0x00, 0x00, 0x01, 0x01, 0x02, 0x02,
		0x03, 0x03, 0x04, 0x04, 0x05, 0x05, 0x06, 0x06,
		0x07, 0x07, 0x08, 0x08, 0x09, 0x09, 0x0a, 0x0a,
		0x0b, 0x0b, 0x0c, 0x0c, 0x0d, 0x0d, 0x00, 0x00,
	},
	DistStart: [32]uint16{
		0x0001, 0x0002, 0x0003, 0x0004, 0x0005, 0x0007, 0x0009, 0x000d,
		0x0011, 0x0019, 0x0021, 0x0031, 0x0041, 0x0061, 0x0081, 0x00c1,
		0x0101, 0x0181, 0x0201, 0x0301, 0x0401, 0x0601, 0x0801, 0x0c01,
		0x1001, 0x1801, 0x2001, 0x3001, 0x4001, 0x6001, 0x0000, 0x0000,
	},
	LenExtraBitCount: [32]uint8{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x01, 0x01, 0x01, 0x01, 0x02, 0x02, 0x02, 0x02,
		0x03, 0x03, 0x03, 0x03, 0x04, 0x04, 0x04, 0x04,
		0x05, 0x05, 0x05, 0x05, 0x00, 0x00, 0x00, 0x00,
	},
	LenStart: [32]uint16{
		0x0003, 0x0004, 0x0005, 0x0006, 0x0007, 0x0008, 0x0009, 0x000a,
		0x000b, 0x000d, 0x000f, 0x0011, 0x0013, 0x0017, 0x001b, 0x001f,
		0x0023, 0x002b, 0x0033, 0x003b, 0x0043, 0x0053, 0x0063, 0x0073,
		0x0083, 0x00a3, 0x00c3, 0x00e3, 0x0102, 0x0103, 0x0000, 0x0000,
	},
}
