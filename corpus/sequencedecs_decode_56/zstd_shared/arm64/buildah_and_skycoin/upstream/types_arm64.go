package zstd

// Declared in the test files of the official package.

type c18DecSymbol uint64

type seqVals struct{ ll, ml, mo int }

type bitReader struct {
	in       []byte
	value    uint64
	cursor   int
	bitsRead uint8
}

type decodeAsmContext struct {
	llTable   []c18DecSymbol
	mlTable   []c18DecSymbol
	ofTable   []c18DecSymbol
	llState   uint64
	mlState   uint64
	ofState   uint64
	iteration int
	seqs      []seqVals
	litRemain int
}

type c18FseState struct {
	dt    []c18DecSymbol
	state c18DecSymbol
}

type sequenceDec struct {
	fse    *c18FakeFse
	state  c18FseState
	repeat bool
}

type c18FakeFse struct{ dummy int }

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
