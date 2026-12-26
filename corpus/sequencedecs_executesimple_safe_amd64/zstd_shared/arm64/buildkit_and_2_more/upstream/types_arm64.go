package zstd

// Declared in the test files of the official package.

type seqVals struct{ ll, ml, mo int }

type executeAsmContext struct {
	seqs        []seqVals
	seqIndex    int
	out         []byte
	history     []byte
	literals    []byte
	outPosition int
	litPosition int
	windowSize  int
	prefetch    bool
}
