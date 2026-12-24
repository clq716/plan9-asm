package zstd

import "testing"

var (
	c18Dec     func(*sequenceDecs, *bitReader, *decodeAsmContext) int
	c18DecBMI2 func(*sequenceDecs, *bitReader, *decodeAsmContext) int
	c18Exec    func(*executeAsmContext) bool
)

// Test scaffolding for the C15 sequenceDecs assembly (decode/executeSimple).
// The structures below mirror the field layouts referenced by the assembly
// (see upstream zstd seqdec_asm.go / bitreader.go / fse_decoder.go).

type c18DecSymbol uint64

func c18NewSym(nbits, addBits uint8, newState uint16, baseline uint32) c18DecSymbol {
	return c18DecSymbol(nbits) | c18DecSymbol(addBits)<<8 | c18DecSymbol(newState)<<16 | c18DecSymbol(baseline)<<32
}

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

const c18TableSize = 512

// c18UniformTable builds a single-symbol FSE table: every lookup returns the
// same symbol and state updates land back inside the uniform table.
func c18UniformTable(base uint32, nbits, addBits uint8) []c18DecSymbol {
	t := make([]c18DecSymbol, c18TableSize)
	sym := c18NewSym(nbits, addBits, 0, base)
	for i := range t {
		t[i] = sym
	}
	return t
}

// c18Stream is the fixed test bitstream: 8 bytes so the bitreader can
// fillFastStart; the set bits make every read (initial states, extra bits,
// state updates) return 1 without overreading the stream.
func c18Stream() []byte {
	return []byte{0, 0, 0, 0, 0, 0, 0xff, 0xff}
}

// brInit mirrors zstd bitReader.init for len(in) >= 8.
func (b *bitReader) brInit(in []byte) {
	b.in = in
	v := in[len(in)-1]
	b.cursor = len(in)
	b.bitsRead = 64
	b.value = 0
	b.cursor -= 8
	b.value = uint64(in[b.cursor]) | uint64(in[b.cursor+1])<<8 |
		uint64(in[b.cursor+2])<<16 | uint64(in[b.cursor+3])<<24 |
		uint64(in[b.cursor+4])<<32 | uint64(in[b.cursor+5])<<40 |
		uint64(in[b.cursor+6])<<48 | uint64(in[b.cursor+7])<<56
	b.bitsRead = 0
	lz := 0
	for i := 7; i >= 0; i-- {
		if v&(1<<uint(i)) != 0 {
			break
		}
		lz++
	}
	b.bitsRead += 8 - uint8(lz)
}

// ---- bitReadState (mirror of the upstream local bit reader) ----

type c18brs struct {
	in       []byte
	value    uint64
	cursor   int
	bitsRead uint8
}

func (b *bitReader) c18State() c18brs {
	return c18brs{in: b.in, value: b.value, cursor: b.cursor, bitsRead: b.bitsRead}
}

func (b *bitReader) c18SetState(s c18brs) {
	b.in, b.value, b.cursor, b.bitsRead = s.in, s.value, s.cursor, s.bitsRead
}

func (s c18brs) fill() c18brs {
	if s.bitsRead < 32 {
		return s
	}
	if s.cursor >= 4 {
		s.cursor -= 4
		v := uint32(s.in[s.cursor]) | uint32(s.in[s.cursor+1])<<8 |
			uint32(s.in[s.cursor+2])<<16 | uint32(s.in[s.cursor+3])<<24
		s.value = (s.value << 32) | uint64(v)
		s.bitsRead -= 32
		return s
	}
	s.bitsRead -= uint8(8 * s.cursor)
	for s.cursor > 0 {
		s.cursor--
		s.value = (s.value << 8) | uint64(s.in[s.cursor])
	}
	return s
}

func (s c18brs) get32(n uint8) (c18brs, uint32) {
	v := uint32((s.value << (s.bitsRead & 63)) >> ((64 - n) & 63))
	s.bitsRead += n
	return s, v
}

func (s c18brs) getBits(n uint8) (c18brs, int) {
	if n == 0 {
		return s, 0
	}
	s, v := s.get32(n)
	return s, int(v)
}

func c18bitMask(n uint8) uint16 {
	if n >= 16 {
		return 0xffff
	}
	return (1 << n) - 1
}

// refDecode ports the upstream zstd generic sequence decode loop
// (seqdec_generic.go decode); it consumes the same bitstream as the assembly
// and produces the expected sequences.
func refDecode(s *sequenceDecs, br *bitReader, ctx *decodeAsmContext) (ret int) {
	const maxMatchLen = 131074
	bs := br.c18State()
	prev0, prev1, prev2 := s.prevOffset[0], s.prevOffset[1], s.prevOffset[2]
	seqs := ctx.seqs
	llTable, mlTable, ofTable := ctx.llTable, ctx.mlTable, ctx.ofTable
	llSt, mlSt, ofSt := c18DecSymbol(ctx.llState), c18DecSymbol(ctx.mlState), c18DecSymbol(ctx.ofState)
	litRemain := ctx.litRemain
	maxBlockSize := 1 << 21

	for i := range seqs {
		if bs.bitsRead > 64 {
			ret = 6
			ctx.iteration = len(seqs) - 1 - i
			return ret
		}
		ll, llB := int(llSt>>32), uint8(llSt>>8)
		ml, mlB := int(mlSt>>32), uint8(mlSt>>8)
		mo, moB := int(ofSt>>32), uint8(ofSt>>8)

		var v int
		bs = bs.fill()
		bs, v = bs.getBits(moB)
		mo += v
		bs, v = bs.getBits(mlB)
		ml += v
		bs, v = bs.getBits(llB)
		ll += v

		if moB > 1 {
			prev2 = prev1
			prev1 = prev0
			prev0 = mo
		} else {
			if ll == 0 {
				mo++
			}
			if mo == 0 {
				mo = prev0
			} else {
				var temp int
				switch mo {
				case 1:
					temp = prev1
				case 2:
					temp = prev2
				default:
					temp = prev0 - 1
				}
				if mo != 1 {
					prev2 = prev1
				}
				prev1 = prev0
				prev0 = temp
				mo = temp
			}
		}
		bs = bs.fill()

		if mo == 0 && ml > 0 {
			ret = 1
			ctx.iteration = len(seqs) - 1 - i
			return ret
		}
		if ml > maxMatchLen {
			ret = 2
			ctx.iteration = len(seqs) - 1 - i
			return ret
		}
		if ll+ml > maxBlockSize {
			ret = 5
			ctx.iteration = len(seqs) - 1 - i
			return ret
		}
		litRemain -= ll
		if litRemain < 0 {
			ret = 4
			ctx.iteration = len(seqs) - 1 - i
			return ret
		}
		seqs[i] = seqVals{ll: ll, ml: ml, mo: mo}
		if i == len(seqs)-1 {
			break
		}
		nBits := uint8(llSt&0xff) + uint8(mlSt&0xff) + uint8(ofSt&0xff)
		if nBits == 0 {
			llSt = llTable[uint64(llSt>>16)&511]
			mlSt = mlTable[uint64(mlSt>>16)&511]
			ofSt = ofTable[uint64(ofSt>>16)&511]
		} else {
			var bits uint32
			bs, bits = bs.get32(nBits)
			lowBits := uint16(bits >> ((uint8(ofSt&0xff) + uint8(mlSt&0xff)) & 31))
			llSt = llTable[(uint64(llSt>>16)+uint64(lowBits))&511]
			lowBits = uint16(bits >> (uint8(ofSt&0xff) & 31))
			lowBits &= c18bitMask(uint8(mlSt&0xff))
			mlSt = mlTable[(uint64(mlSt>>16)+uint64(lowBits))&511]
			lowBits = uint16(bits) & c18bitMask(uint8(ofSt&0xff))
			ofSt = ofTable[(uint64(ofSt>>16)+uint64(lowBits))&511]
		}
	}
	ctx.litRemain = litRemain
	ctx.iteration = -1
	s.prevOffset = [3]int{prev0, prev1, prev2}
	br.c18SetState(bs)
	return 0
}

// refExecute ports the upstream generic executeSimple copy semantics
// (literals followed by a forward-overlap-safe match copy).
func refExecute(ctx *executeAsmContext) (bool, []byte) {
	out := ctx.out
	hist := ctx.history
	t := ctx.outPosition
	lits := ctx.literals
	for i := ctx.seqIndex; i < len(ctx.seqs); i++ {
		seq := ctx.seqs[i]
		if seq.mo > t+len(hist) || seq.mo > ctx.windowSize {
			ctx.outPosition = t
			ctx.seqIndex = i
			return false, out[:t]
		}
		copy(out[t:], lits[:seq.ll])
		t += seq.ll
		lits = lits[seq.ll:]

		ml := seq.ml
		if v := seq.mo - t; v > 0 {
			start := len(hist) - v
			if ml > v {
				copy(out[t:], hist[start:])
				t += v
				ml -= v
			} else {
				copy(out[t:], hist[start:start+ml])
				t += ml
				continue
			}
		}
		start := t - seq.mo
		for j := 0; j < ml; j++ {
			out[t+j] = out[start+j]
		}
		t += ml
	}
	ctx.outPosition = t
	ctx.litPosition = len(ctx.literals) - len(lits)
	ctx.seqIndex = len(ctx.seqs)
	return true, out[:t]
}

func c18NewDecodeCtx(n int, literals []byte, llBase, mlBase, ofBase uint32) (*decodeAsmContext, *sequenceDecs, *bitReader, []seqVals) {
	llTable := c18UniformTable(llBase, 1, 0)
	mlTable := c18UniformTable(mlBase, 1, 0)
	ofTable := c18UniformTable(ofBase, 1, 2)
	seqs := make([]seqVals, n)
	ctx := &decodeAsmContext{
		llTable:   llTable,
		mlTable:   mlTable,
		ofTable:   ofTable,
		iteration: n - 1,
		seqs:      seqs,
		litRemain: len(literals),
	}
	s := &sequenceDecs{
		prevOffset: [3]int{1, 4, 8},
		literals:   literals,
		windowSize: 1 << 20,
		nSeqs:      n,
	}
	br := &bitReader{}
	stream := c18Stream()
	br.brInit(stream)
	// Initial states: read tableLog(=1) bits in upstream order ll, of, ml.
	bs := br.c18State()
	bs, v1 := bs.getBits(1)
	bs, v2 := bs.getBits(1)
	bs, v3 := bs.getBits(1)
	br.c18SetState(bs)
	ctx.llState = uint64(llTable[v1])
	ctx.ofState = uint64(ofTable[v2])
	ctx.mlState = uint64(mlTable[v3])
	return ctx, s, br, seqs
}

func TestC15Decode(t *testing.T) {
	if c18Dec == nil {
		t.Skip("no decode assembly for this architecture")
	}
	literals := make([]byte, 16)
	n := 5
	ctx, s, br, seqs := c18NewDecodeCtx(n, literals, 2, 2, 4)

	wantRet := refDecode(s, br, ctx)
	wantSeqs := append([]seqVals(nil), seqs...)
	wantPrev := s.prevOffset
	wantLit := ctx.litRemain
	wantIter := ctx.iteration
	if wantRet != 0 {
		t.Fatalf("reference decode failed with code %d", wantRet)
	}
	if wantSeqs[0] != (seqVals{ll: 2, ml: 2, mo: 7}) {
		t.Fatalf("unexpected first reference sequence: %+v (all %v)", wantSeqs[0], wantSeqs)
	}
	if wantPrev != [3]int{4, 4, 4} || wantLit != 6 || wantIter != -1 {
		t.Fatalf("unexpected reference state: prev=%v lit=%d iter=%d seqs=%v", wantPrev, wantLit, wantIter, wantSeqs)
	}

	// Fresh setup for the assembly under test.
	ctx2, s2, br2, seqs2 := c18NewDecodeCtx(n, literals, 2, 2, 4)
	ret := c18Dec(s2, br2, ctx2)
	if ret != 0 {
		t.Fatalf("asm decode returned error code %d", ret)
	}
	for i := range seqs2 {
		if seqs2[i] != wantSeqs[i] {
			t.Errorf("seqs[%d] = %+v, want %+v", i, seqs2[i], wantSeqs[i])
		}
	}
	if s2.prevOffset != wantPrev {
		t.Errorf("prevOffset = %v, want %v", s2.prevOffset, wantPrev)
	}
	if ctx2.litRemain != wantLit {
		t.Errorf("litRemain = %d, want %d", ctx2.litRemain, wantLit)
	}
	if ctx2.iteration != wantIter {
		t.Errorf("iteration = %d, want %d", ctx2.iteration, wantIter)
	}
}

func TestC15DecodeErrors(t *testing.T) {
	if c18Dec == nil {
		t.Skip("no decode assembly for this architecture")
	}
	literals := make([]byte, 16)
	// Match length too big -> error 2.
	ctx, s, br, _ := c18NewDecodeCtx(2, literals, 2, 0x40000, 4)
	if ret := c18Dec(s, br, ctx); ret != 2 {
		t.Errorf("ml-too-big: ret = %d, want 2", ret)
	}
	// Not enough literals -> error 4.
	ctx, s, br, _ = c18NewDecodeCtx(2, literals, 1000, 2, 4)
	if ret := c18Dec(s, br, ctx); ret != 4 {
		t.Errorf("not-enough-literals: ret = %d, want 4", ret)
	}
}

func TestC15Execute(t *testing.T) {
	if c18Exec == nil {
		t.Skip("no execute assembly for this architecture")
	}
	history := make([]byte, 64)
	for i := range history {
		history[i] = byte(0x40 + i)
	}
	literals := make([]byte, 16)
	for i := range literals {
		literals[i] = byte(0x20 + i)
	}
	seqs := []seqVals{{ll: 4, ml: 6, mo: 12}, {ll: 3, ml: 8, mo: 1}, {ll: 2, ml: 32, mo: 5}, {ll: 7, ml: 3, mo: 3}}
	out := make([]byte, 65)

	mctx := &executeAsmContext{seqs: append([]seqVals(nil), seqs...), out: out, history: history, literals: literals, windowSize: 1 << 20}
	ok, wantOut := refExecute(mctx)
	if !ok {
		t.Fatalf("reference execute failed")
	}
	if len(wantOut) != 65 {
		t.Fatalf("reference out len = %d, want 65", len(wantOut))
	}
	actx := &executeAsmContext{seqs: append([]seqVals(nil), seqs...), out: out, history: history, literals: literals, windowSize: 1 << 20}
	if ret := c18Exec(actx); !ret {
		t.Fatalf("asm execute returned false")
	}
	for i := range wantOut {
		if out[i] != wantOut[i] {
			t.Fatalf("out[%d] = %02x, want %02x (out %x)", i, out[i], wantOut[i], out)
		}
	}
	if actx.outPosition != mctx.outPosition {
		t.Errorf("outPosition = %d, want %d", actx.outPosition, mctx.outPosition)
	}
	if actx.litPosition != 16 {
		t.Errorf("litPosition = %d, want 16", actx.litPosition)
	}
	if actx.seqIndex != len(seqs) {
		t.Errorf("seqIndex = %d, want %d", actx.seqIndex, len(seqs))
	}
}

func BenchmarkC15Decode(b *testing.B) {
	if c18Dec == nil {
		b.Skip("no decode assembly for this architecture")
	}
	literals := make([]byte, 16)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx, s, br, _ := c18NewDecodeCtx(5, literals, 2, 2, 4)
		_ = c18Dec(s, br, ctx)
	}
}

func BenchmarkC15Execute(b *testing.B) {
	if c18Exec == nil {
		b.Skip("no execute assembly for this architecture")
	}
	history := make([]byte, 64)
	literals := make([]byte, 16)
	seqs := []seqVals{{ll: 4, ml: 6, mo: 12}, {ll: 3, ml: 8, mo: 1}, {ll: 2, ml: 32, mo: 5}, {ll: 7, ml: 3, mo: 3}}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx := &executeAsmContext{seqs: seqs, out: make([]byte, 65), history: history, literals: literals, windowSize: 1 << 20}
		_ = c18Exec(ctx)
	}
}
