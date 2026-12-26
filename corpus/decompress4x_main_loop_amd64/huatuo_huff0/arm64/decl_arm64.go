// Origin: the context type from klauspost/compress, huff0/decompress_amd64.go (BSD-3-Clause).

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

type decompress4xContext struct {
	pbr      *[4]bitReaderShifted
	peekBits uint8 // 64 - table log
	out      *byte
	dstEvery int
	tbl      *dEntrySingle
	decoded  int
	limit    *byte
}

// decompress4x_main_loop decodes four huff0 streams at once, 2 symbols of each per
// iteration, to out, out+dstEvery, out+2*dstEvery and out+3*dstEvery. After the
// iteration that starts at or behind limit, or that leaves a stream with less
// than four unread bytes after refilling it, it stores the readers and sets
// decoded to the number of bytes written to all four parts.
//
// The table has 1<<(64-peekBits) entries of 1 to 11 bits. Every reader needs
// off >= 4 and bitsRead <= 64. At least one iteration is executed, and the last one starts
// 0 or 1 byte behind limit, so out needs room for 2 or 3 bytes behind limit in each part:
// for every full pair of bytes, counted from out, up to and including the one with limit.
// Decompress4X of klauspost/compress can provide less if the capacity of dst is not a multiple
// of 4. Corrupt input then leads to up to 2 bytes behind dst, as on amd64.
// in, tbl and out must not overlap.
func decompress4x_main_loop(ctx *decompress4xContext) {
	// Copying the table pays for itself after about 1 KB of output.
	if ctx.pbr[3].off < 500 || ctx.peekBits > 60 {
		decompress4x_main_loop_asm(ctx, nil)
		return
	}
	wide := wideTables.Get().(*[2048]uint32)
	decompress4x_main_loop_asm(ctx, wide)
	wideTables.Put(wide)
}

// decompress4x_main_loop_asm is decompress4x_main_loop. wide is nil or
// scratch space for a copy of the table, which then needs 16 entries or more.
//
//go:noescape
func decompress4x_main_loop_asm(ctx *decompress4xContext, wide *[2048]uint32)
