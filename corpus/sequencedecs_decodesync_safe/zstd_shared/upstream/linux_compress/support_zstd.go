//go:build (amd64 || arm64) && !noasm && gc

// Test-support definitions for the zstd sequence decoder under test. Ported
// from the upstream klauspost/compress zstd package version recorded in
// testdata/sources.json (bitreader.go, fse_decoder.go, seqdec.go,
// seqdec_asm.go / seqdec_amd64.go) without the unrelated decoder machinery.
package zstd

import (
	"bytes"
	"encoding/binary"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math/bits"
	"os"
	"strconv"
	"strings"
)

const (
	tablelogAbsoluteMax = 9
	maxMemoryUsage      = tablelogAbsoluteMax + 2
	maxTableLog         = maxMemoryUsage - 2
	maxTablesize        = 1 << maxTableLog
	maxTableMask        = (1 << maxTableLog) - 1
	minTablelog         = 5
	maxSymbolValue      = 255
	maxCompressedBlockSize = 128 << 10
	compressedBlockOverAlloc = 16
	maxMatchLen            = 131074
	maxOffsetBits          = 30
)

const (
	noError                  = 0
	errorMatchLenOfsMismatch = 1
	errorMatchLenTooBig      = 2
	errorMatchOffTooBig      = 3
	errorNotEnoughLiterals   = 4
	errorNotEnoughSpace      = 5
	errorOverread            = 6
)

const syncExtraTail = 7

var sinkZstd byte

type decSymbol uint64

type fseDecoder struct {
	dt             [maxTablesize]decSymbol
	symbolLen      uint16
	actualTableLog uint8
	maxBits        uint8
	stateTable     [256]uint16
	norm           [maxSymbolValue + 1]int16
	preDefined     bool
}

type fseState struct {
	dt    []decSymbol
	state decSymbol
}

func (s *fseState) init(br *bitReader, tableLog uint8, dt []decSymbol) {
	s.dt = dt
	br.fill()
	s.state = dt[br.getBits(tableLog)]
}

type sequenceDec struct {
	fse    *fseDecoder
	state  fseState
	repeat bool
}

func (s *sequenceDec) init(br *bitReader) error {
	if s.fse == nil {
		return errors.New("sequence decoder not defined")
	}
	s.state.init(br, s.fse.actualTableLog, s.fse.dt[:1<<s.fse.actualTableLog])
	return nil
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

type seqVals struct {
	ll, ml, mo int
}

type bitReader struct {
	in       []byte
	value    uint64
	cursor   int
	bitsRead uint8
}

func (b *bitReader) init(in []byte) error {
	if len(in) < 1 {
		return errors.New("corrupt stream: too short")
	}
	b.in = in
	v := in[len(in)-1]
	if v == 0 {
		return errors.New("corrupt stream, did not find end of stream")
	}
	b.cursor = len(in)
	b.bitsRead = 64
	b.value = 0
	if len(in) >= 8 {
		b.fillFastStart()
	} else {
		b.fill()
		b.fill()
	}
	b.bitsRead += 8 - uint8(highBits(uint32(v)))
	return nil
}

func (b *bitReader) getBits(n uint8) int {
	if n == 0 {
		return 0
	}
	return int(b.get32BitsFast(n))
}

func (b *bitReader) get32BitsFast(n uint8) uint32 {
	const regMask = 64 - 1
	v := uint32((b.value << (b.bitsRead & regMask)) >> ((regMask + 1 - n) & regMask))
	b.bitsRead += n
	return v
}

func (b *bitReader) fillFast() {
	if b.bitsRead < 32 {
		return
	}
	b.cursor -= 4
	b.value = (b.value << 32) | uint64(binary.LittleEndian.Uint32(b.in[b.cursor:]))
	b.bitsRead -= 32
}

func (b *bitReader) fillFastStart() {
	b.cursor -= 8
	b.value = binary.LittleEndian.Uint64(b.in[b.cursor:])
	b.bitsRead = 0
}

func (b *bitReader) fill() {
	if b.bitsRead < 32 {
		return
	}
	if b.cursor >= 4 {
		b.cursor -= 4
		b.value = (b.value << 32) | uint64(binary.LittleEndian.Uint32(b.in[b.cursor:]))
		b.bitsRead -= 32
		return
	}
	b.bitsRead -= uint8(8 * b.cursor)
	for b.cursor > 0 {
		b.cursor -= 1
		b.value = (b.value << 8) | uint64(b.in[b.cursor])
	}
}

func (b *bitReader) finished() bool {
	return b.cursor == 0 && b.bitsRead >= 64
}

func (b *bitReader) overread() bool {
	return b.bitsRead > 64
}

func (b *bitReader) remain() uint {
	return 8*uint(b.cursor) + 64 - uint(b.bitsRead)
}

func (b *bitReader) close() error {
	b.in = nil
	b.cursor = 0
	if !b.finished() {
		return fmt.Errorf("%d extra bits on block, should be 0", b.remain())
	}
	if b.bitsRead > 64 {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func highBits(val uint32) (n uint32) {
	return uint32(bits.Len32(val) - 1)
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

type decodeAsmContext struct {
	llTable   []decSymbol
	mlTable   []decSymbol
	ofTable   []decSymbol
	llState   uint64
	mlState   uint64
	ofState   uint64
	iteration int
	seqs      []seqVals
	litRemain int
}

type executeAsmContext struct {
	seqs        []seqVals
	seqIndex    int
	out         []byte
	history     []byte
	literals    []byte
	outPosition int
	litPosition int
	windowSize  int
}

// Expected layout constants checked by the tests (amd64 Go 1.26 ABI).
const (
	ctxSyncSize = 232
	seqDecSize  = 288
	seqDecsSize = 304
)

type testingTB interface {
	Helper()
	Fatalf(format string, args ...any)
}

type seqFixture struct {
	Name     string
	N        int
	Lits     int
	Win      int
	InitPrev [3]int
	Prev     [3]int
	Blk      []byte
	Seq      []seqVals
	SumLL    int
	SumML    int
}

func loadFixture(t testingTB, name string) *seqFixture {
	t.Helper()
	f := &seqFixture{Name: name}
	var p0, p1, p2, win int
	n, err := fmt.Sscanf(name, "n-%d-lits-%d-prev-%d-%d-%d-win-%d", &f.N, &f.Lits, &p0, &p1, &p2, &win)
	if err != nil || n != 6 {
		t.Fatalf("fixture name %q: %v (n=%d)", name, err, n)
	}
	f.InitPrev = [3]int{p0, p1, p2}
	f.Win = win
	blk, err := os.ReadFile("testdata/" + name + ".blk")
	if err != nil {
		t.Fatalf("read fixture blk: %v", err)
	}
	f.Blk = blk
	want, err := os.ReadFile("testdata/" + name + ".want.csv")
	if err != nil {
		t.Fatalf("read fixture want: %v", err)
	}
	recs, err := csv.NewReader(bytes.NewReader(want)).ReadAll()
	if err != nil || len(recs) == 0 {
		t.Fatalf("parse want csv: %v", err)
	}
	for i := 0; i < 3; i++ {
		v, err := strconv.Atoi(strings.TrimSpace(recs[0][i]))
		if err != nil {
			t.Fatalf("want prev: %v", err)
		}
		f.Prev[i] = v
	}
	for _, rec := range recs[1:] {
		var q seqVals
		q.mo, _ = strconv.Atoi(strings.TrimSpace(rec[0]))
		q.ml, _ = strconv.Atoi(strings.TrimSpace(rec[1]))
		q.ll, _ = strconv.Atoi(strings.TrimSpace(rec[2]))
		f.Seq = append(f.Seq, q)
		f.SumLL += q.ll
		f.SumML += q.ml
	}
	if len(f.Seq) != f.N {
		t.Fatalf("fixture %s: %d sequences in want, name says %d", name, len(f.Seq), f.N)
	}
	return f
}

// initFixtureState reads the three serialized FSE decoders followed by the
// sequence bitstream and initializes the decoders exactly like upstream
// readDecoders + DecodeAll block setup.
func initFixtureState(t testingTB, f *seqFixture) (*sequenceDecs, *bitReader, []byte) {
	t.Helper()
	r := bytes.NewReader(f.Blk)
	lit := &fseDecoder{}
	ml := &fseDecoder{}
	of := &fseDecoder{}
	for _, d := range []*fseDecoder{lit, ml, of} {
		for _, dst := range []any{&d.dt, &d.symbolLen, &d.actualTableLog, &d.maxBits, &d.stateTable, &d.norm, &d.preDefined} {
			if err := binary.Read(r, binary.LittleEndian, dst); err != nil {
				t.Fatalf("read fse decoder: %v", err)
			}
		}
	}
	remain, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read bitstream: %v", err)
	}
	s := &sequenceDecs{
		litLengths:   sequenceDec{fse: lit},
		matchLengths: sequenceDec{fse: ml},
		offsets:      sequenceDec{fse: of},
		prevOffset:   f.InitPrev,
		nSeqs:        f.N,
		windowSize:   f.Win,
	}
	s.maxBits = s.litLengths.fse.maxBits + s.offsets.fse.maxBits + s.matchLengths.fse.maxBits
	br := &bitReader{}
	s.br = br
	if err := br.init(remain); err != nil {
		t.Fatalf("br.init: %v", err)
	}
	if err := s.litLengths.init(br); err != nil {
		t.Fatalf("litLengths.init: %v", err)
	}
	if err := s.offsets.init(br); err != nil {
		t.Fatalf("offsets.init: %v", err)
	}
	if err := s.matchLengths.init(br); err != nil {
		t.Fatalf("matchLengths.init: %v", err)
	}
	return s, br, remain
}

func lte56(s *sequenceDecs) bool {
	return s.maxBits+s.offsets.fse.actualTableLog+s.matchLengths.fse.actualTableLog+s.litLengths.fse.actualTableLog <= 56
}

func fillPattern(dst []byte, mul, add byte) {
	for i := range dst {
		dst[i] = byte(i)*mul + add
	}
}

// applySequences is an independent Go implementation of the sequence
// execution performed by decodeSync/executeSimple (literal copies plus
// byte-wise overlapping match copies from out or history).
func applySequences(prefix, literals, history []byte, seqs []seqVals, windowSize int) ([]byte, error) {
	out := append([]byte(nil), prefix...)
	litPos := 0
	for _, q := range seqs {
		if q.ll > len(literals)-litPos {
			return nil, fmt.Errorf("unexpected literal count, want %d bytes, but only %d is available", q.ll, len(literals)-litPos)
		}
		out = append(out, literals[litPos:litPos+q.ll]...)
		litPos += q.ll
		if q.mo == 0 && q.ml > 0 {
			return nil, fmt.Errorf("zero matchoff and matchlen (%d) > 0", q.ml)
		}
		if q.mo > len(out)+len(history) || q.mo > windowSize {
			return nil, fmt.Errorf("match offset (%d) bigger than current history (%d)", q.mo, len(out)+len(history))
		}
		for k := 0; k < q.ml; k++ {
			pos := len(out) - q.mo
			if pos >= 0 {
				out = append(out, out[pos])
			} else {
				out = append(out, history[len(history)+pos])
			}
		}
	}
	out = append(out, literals[litPos:]...)
	return out, nil
}
