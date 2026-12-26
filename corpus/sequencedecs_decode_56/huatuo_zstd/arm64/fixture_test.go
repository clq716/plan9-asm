//go:build arm64 || plan9_record

package zstd

import (
	"compress/flate"
	"encoding/base64"
	"encoding/binary"
	"io"
	"strings"
	"testing"

	"plan9asm/internal/golden"
)

// portFixture returns a real block with 1525 sequences, taken from
// zstd/testdata/seqs.zip of klauspost/compress (BSD-3-Clause): three tables and the
// bit stream, after the initial states have been read.
func portFixture() (sequenceDecs, bitReader, decodeAsmContext) {
	raw, err := io.ReadAll(flate.NewReader(base64.NewDecoder(base64.StdEncoding, strings.NewReader(portFixtureData))))
	if err != nil {
		panic(err)
	}
	tab := make([]decSymbol, 3*512)
	for i := range tab {
		tab[i] = decSymbol(binary.LittleEndian.Uint64(raw[8*i:]))
	}
	ctx := decodeAsmContext{
		llTable: tab[:512], mlTable: tab[512:1024], ofTable: tab[1024:],
		llState: 0x740001, mlState: 0x2300800107, ofState: 0x7fd00a00b05,
		iteration: 1524, seqs: make([]seqVals, 1525), litRemain: 1498 + 7,
	}
	return sequenceDecs{prevOffset: [3]int{2009476, 797934, 2994405}}, *portReader(raw[8*len(tab):], 42891, 0), ctx
}

func TestPortFixture(t *testing.T) {
	rec := golden.Open(t, "fixture")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		s, br, ctx := portFixture()
		c := rec.Case(im.Name, "real", br.in, ctx.llTable, ctx.mlTable, ctx.ofTable)
		got := im.Fn(&s, &br, &ctx)
		// prevOffset as listed by upstream; all bits have to be used
		if got != 0 || s.prevOffset != [3]int{3699453, 99763, 3377} || br.cursor != 0 || br.bitsRead != 64 {
			t.Fatalf("%s: code %d, prevOffset %v, cursor %d, bitsRead %d", im.Name, got, s.prevOffset, br.cursor, br.bitsRead)
		}
		c.Out(got, ctx.seqs, ctx.iteration, ctx.litRemain, s.seqSize, s.prevOffset, br.value)
	})
}

const portFixtureData = "" +
	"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"
