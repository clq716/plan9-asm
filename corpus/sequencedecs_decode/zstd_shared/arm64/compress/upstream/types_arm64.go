package zstd

// Declared in the test files of the official package.

type c15DecSymbol uint64

type seqVals struct{ ll, ml, mo int }

type bitReader struct {
	in       []byte
	value    uint64
	cursor   int
	bitsRead uint8
}

type decodeAsmContext struct {
	llTable   []c15DecSymbol
	mlTable   []c15DecSymbol
	ofTable   []c15DecSymbol
	llState   uint64
	mlState   uint64
	ofState   uint64
	iteration int
	seqs      []seqVals
	litRemain int
}

type c15FseState struct {
	dt    []c15DecSymbol
	state c15DecSymbol
}

type sequenceDec struct {
	fse    *c15FakeFse
	state  c15FseState
	repeat bool
}

type c15FakeFse struct{ dummy int }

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
