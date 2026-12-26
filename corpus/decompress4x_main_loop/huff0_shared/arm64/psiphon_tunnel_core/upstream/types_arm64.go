package huff0

// Declared in the test files of the official package.

type dEntrySingle struct{ entry uint16 }

type bitReaderShifted struct {
	in       []byte
	off      uint
	value    uint64
	bitsRead uint8
}

type decompress4xContext struct {
	pbr      *[4]bitReaderShifted
	peekBits uint8
	out      *byte
	dstEvery int
	tbl      *dEntrySingle
	decoded  int
	limit    *byte
	ilowest  *byte
	ip       [4]*byte
	inner    *byte
}
