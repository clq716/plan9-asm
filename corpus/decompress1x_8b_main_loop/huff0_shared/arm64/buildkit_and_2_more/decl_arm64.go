package huff0

type dEntrySingle struct{ entry uint16 }

type bitReaderShifted struct {
	in       []byte
	off      uint
	value    uint64
	bitsRead uint8
}

type decompress1xContext struct {
	pbr      *bitReaderShifted
	peekBits uint8
	out      *byte
	outCap   int
	tbl      *dEntrySingle
	decoded  int
	ilowest  *byte
	ip       *byte
}

//go:noescape
func decompress1x_8b_main_loop_arm64(ctx *decompress1xContext)
