package huff0

import "sync"

var wideTables = sync.Pool{New: func() any { return new([2048]uint32) }}

// bitReaderShifted reads a stream from its end. value holds the next bits at
// the top, its lowest bitsRead bits are used up; in[:off] is not read yet.
type bitReaderShifted struct {
	in       []byte
	off      uint
	value    uint64
	bitsRead uint8
}

// dEntrySingle is symbol<<8 | code length.
type dEntrySingle struct {
	entry uint16
}

type decompress1xContext struct {
	pbr      *bitReaderShifted
	peekBits uint8 // 64 - table log
	out      *byte
	outCap   int
	tbl      *dEntrySingle
	decoded  int
}

// decompress1x_main_loop decodes one huff0 stream, four symbols per iteration, as long as
// the reader has at least eight unread bytes. Then it stores the reader and
// sets decoded to the number of bytes written. If an iteration would start with
// four or less bytes left in the output (or outCap < 4), decoded is -1, the
// reader is not stored, but the bytes decoded so far are in out.
//
// The table has 1<<(64-peekBits) entries of 1 to 11 bits, bitsRead must be
// at most 64. in, tbl and out must not overlap.
func decompress1x_main_loop(ctx *decompress1xContext) {
	// Copying the table pays for itself after about 500 symbols.
	if ctx.pbr.off < 500 || ctx.peekBits > 60 {
		decompress1x_main_loop_asm(ctx, nil)
		return
	}
	wide := wideTables.Get().(*[2048]uint32)
	decompress1x_main_loop_asm(ctx, wide)
	wideTables.Put(wide)
}

// decompress1x_main_loop_asm is decompress1x_main_loop. wide is nil or scratch
// space for a copy of the table, which then needs 16 entries or more.
//
//go:noescape
func decompress1x_main_loop_asm(ctx *decompress1xContext, wide *[2048]uint32)
