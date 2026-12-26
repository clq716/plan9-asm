package zstd

// Declared in the test files of the official package.

type bitReader struct {
	in       []byte
	value    uint64
	cursor   int
	bitsRead uint8
}

type fseDecoder struct{}

type decSymbol uint64

type fseState struct {
	dt    []decSymbol
	state decSymbol
}

type sequenceDec struct {
	fse    *fseDecoder
	state  fseState
	repeat bool
}

type sequenceDecs struct {
	litLengths   sequenceDec
	offsets      sequenceDec
	matchLengths sequenceDec
	prevOffset   [3]int
	dict         []byte
	literals     []byte
	out          []byte
	nSeqs        int
	br           *bitReader
	seqSize      int
	windowSize   int
	maxBits      uint8
	maxSyncLen   uint64
	limitToCap   bool
	outputLimit  int
}

type decodeSyncAsmContext struct {
	llTable     []decSymbol
	mlTable     []decSymbol
	ofTable     []decSymbol
	llState     uint64
	mlState     uint64
	ofState     uint64
	iteration   int
	litRemain   int
	out         []byte
	outPosition int
	literals    []byte
	litPosition int
	history     []byte
	windowSize  int
	ll          int
	ml          int
	mo          int
}
