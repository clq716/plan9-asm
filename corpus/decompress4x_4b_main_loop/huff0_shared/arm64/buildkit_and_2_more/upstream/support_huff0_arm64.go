//go:build (amd64 || arm64) && !appengine && !noasm && gc

// Test-support definitions for the huff0 asm loop under test. Ported from the
// upstream klauspost/compress huff0 package version recorded in
// testdata/sources.json (bitreader.go, decompress_asm.go, decompress.go).
// Only the state, bit-reader and table-building code used by the caller and
// tests is carried here.
package huff0

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math/bits"
	"os"
)

var sinkHuff0 byte

const (
	tableLogMax   = 11
	fastSymbols   = 5
	fast8bSymbols = 7
	fast4bSymbols = 14
)

type dEntrySingle struct{ entry uint16 }

func load64(b []byte, i int) uint64 { return binary.LittleEndian.Uint64(b[i : i+8]) }
func load32(b []byte, i int) uint32 { return binary.LittleEndian.Uint32(b[i : i+4]) }

func highBit32(val uint32) uint32 { return uint32(bits.Len32(val) - 1) }

type bitReaderShifted struct {
	in       []byte
	off      uint
	value    uint64
	bitsRead uint8
}

func (b *bitReaderShifted) init(in []byte) error {
	if len(in) < 1 {
		return errors.New("corrupt stream: too short")
	}
	b.in = in
	b.off = uint(len(in))
	v := in[len(in)-1]
	if v == 0 {
		return errors.New("corrupt stream, did not find end of stream")
	}
	b.bitsRead = 64
	b.value = 0
	if len(in) >= 8 {
		b.fillFastStart()
	} else {
		b.fill()
		b.fill()
	}
	b.advance(8 - uint8(highBit32(uint32(v))))
	return nil
}

func (b *bitReaderShifted) peekBitsFast(n uint8) uint16 {
	return uint16(b.value >> ((64 - n) & 63))
}

func (b *bitReaderShifted) advance(n uint8) {
	b.bitsRead += n
	b.value <<= n & 63
}

func (b *bitReaderShifted) fillFastStart() {
	b.value = load64(b.in, int(b.off)-8)
	b.bitsRead = 0
	b.off -= 8
}

func (b *bitReaderShifted) fill() {
	if b.bitsRead < 32 {
		return
	}
	if b.off > 4 {
		low := load32(b.in, int(b.off)-4)
		b.value |= uint64(low) << ((b.bitsRead - 32) & 63)
		b.bitsRead -= 32
		b.off -= 4
		return
	}
	for b.off > 0 {
		b.value |= uint64(b.in[b.off-1]) << ((b.bitsRead - 8) & 63)
		b.bitsRead -= 8
		b.off--
	}
}

func (b *bitReaderShifted) remaining() uint {
	return b.off*8 + uint(64-b.bitsRead)
}

func (b *bitReaderShifted) canUseAsm() bool { return b.off >= 8 }

func (b *bitReaderShifted) prepareForAsm() {
	if b.bitsRead >= 8 {
		b.off--
		b.value = load64(b.in, int(b.off))
		b.bitsRead -= 8
	}
}

func (b *bitReaderShifted) restoreFromAsm() error {
	off := int(b.off)
	consumed := uint(bits.TrailingZeros64(b.value))
	if off < 0 {
		if off < -7 {
			return errors.New("corruption detected: stream underrun")
		}
		consumed += uint(-off) * 8
		if consumed > 64 {
			return errors.New("corruption detected: stream underrun")
		}
		off = 0
	}
	if off+8 > len(b.in) {
		return errors.New("corruption detected: stream overrun")
	}
	b.off = uint(off)
	b.bitsRead = uint8(consumed)
	if consumed >= 64 {
		b.value = 0
	} else {
		b.value = load64(b.in, int(b.off)) << consumed
	}
	return nil
}

func (b *bitReaderShifted) close() error {
	b.in = nil
	if b.remaining() > 0 {
		return fmt.Errorf("corrupt input: %d bits remain on stream", b.remaining())
	}
	if b.bitsRead > 64 {
		return errors.New("unexpected EOF")
	}
	return nil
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
	inner    *byte}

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

const (
	ctx4WantSize  = 104
	ctx4WantInner = 96
	ctx1WantSize  = 64
)

// parseTable implements the raw-weight branch of upstream huff0.ReadTable and
// fills the single-symbol decode table using the same rank allocation loop.
func parseTable(src []byte) (tbl []dEntrySingle, tableLog uint8, remain []byte, err error) {
	if len(src) <= 1 {
		return nil, 0, nil, errors.New("input too small for table")
	}
	iSize := int(src[0])
	if iSize < 128 {
		return nil, 0, nil, fmt.Errorf("sample uses FSE-compressed weights (header %d); parser supports raw weights only", iSize)
	}
	oSize := iSize - 127
	iSize = (oSize + 1) / 2
	if iSize+1 > len(src) {
		return nil, 0, nil, errors.New("input too small for table")
	}
	weights := make([]uint8, 0, oSize+1)
	for n := 0; n < oSize; n += 2 {
		v := src[1+n/2]
		weights = append(weights, v>>4)
		if n+1 < oSize {
			weights = append(weights, v&15)
		}
	}
	var rankStats [16]uint32
	weightTotal := uint32(0)
	for _, v := range weights {
		if v > tableLogMax {
			return nil, 0, nil, errors.New("corrupt input: weight too large")
		}
		v2 := v & 15
		rankStats[v2]++
		weightTotal += (1 << v2) >> 1
	}
	if weightTotal == 0 {
		return nil, 0, nil, errors.New("corrupt input: weights zero")
	}
	tl := highBit32(weightTotal) + 1
	if tl > tableLogMax {
		return nil, 0, nil, errors.New("corrupt input: tableLog too big")
	}
	tableLog = uint8(tl)
	total := uint32(1) << tl
	rest := total - weightTotal
	verif := uint32(1) << highBit32(rest)
	lastWeight := highBit32(rest) + 1
	if verif != rest {
		return nil, 0, nil, errors.New("corrupt input: last value not power of two")
	}
	weights = append(weights, uint8(lastWeight))
	rankStats[lastWeight]++
	if rankStats[1] < 2 || rankStats[1]&1 != 0 {
		return nil, 0, nil, errors.New("corrupt input: min elt size, even check failed")
	}
	var nextRankStart uint32
	for n := uint8(1); n < uint8(tl)+1; n++ {
		current := nextRankStart
		nextRankStart += rankStats[n] << (n - 1)
		rankStats[n] = current
	}
	tbl = make([]dEntrySingle, 1<<tl)
	for n, w := range weights {
		if w == 0 {
			continue
		}
		length := (uint32(1) << w) >> 1
		d := dEntrySingle{entry: uint16(tableLog+1-w) | (uint16(n) << 8)}
		rank := &rankStats[w]
		single := tbl[*rank : *rank+length]
		for i := range single {
			single[i] = d
		}
		*rank += length
	}
	return tbl, tableLog, src[1+iSize:], nil
}

func loadSample(t testingTB, name string) (comp, plain []byte) {
	t.Helper()
	var err error
	comp, err = os.ReadFile("testdata/" + name + ".bin")
	if err != nil {
		t.Fatalf("read sample: %v", err)
	}
	plain, err = os.ReadFile("testdata/" + name + ".plain")
	if err != nil {
		t.Fatalf("read plain: %v", err)
	}
	return comp, plain
}

type testingTB interface {
	Helper()
	Fatalf(format string, args ...any)
}
