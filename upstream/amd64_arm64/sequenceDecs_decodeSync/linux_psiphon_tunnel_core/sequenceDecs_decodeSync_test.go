package zstd

import (
	"encoding/binary"
	"math/rand"
	"unsafe"
	"testing"
)

// Mirror type definitions from upstream klauspost/compress zstd
// (bitreader.go, seqdec.go, fse_decoder.go, seqdec_asm.go). The asm addresses
// these fields by fixed offsets; TestSeqDecLayout asserts every offset used.
type bitReader struct {
	in       []byte
	value    uint64
	cursor   int
	bitsRead uint8
}

type fseDecoder struct{}

type decSymbol uint64

type fseState struct {
	dt    []decSymbol
	state decSymbol
}

type sequenceDec struct {
	fse    *fseDecoder
	state  fseState
	repeat bool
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

type asmOpts struct {
	secondFill    bool
	slack         int
	clampTempZero bool
}

const (
	maxTablesize = 512
	noError      = 0
	errorMatchLenOfsMismatch = 1
	errorMatchLenTooBig      = 2
	errorMatchOffTooBig      = 3
	errorNotEnoughLiterals   = 4
	errorNotEnoughSpace      = 5
	errorOverread            = 6
	maxMatchLen              = 131074
	compressedBlockOverAlloc = 32
)

func symT(nbits, addBits uint8, newState uint16, baseline uint32) decSymbol {
	return decSymbol(nbits) | decSymbol(addBits)<<8 | decSymbol(newState)<<16 | decSymbol(baseline)<<32
}

func TestSeqDecLayout(t *testing.T) {
	if unsafe.Sizeof(bitReader{}) != 48 ||
		unsafe.Offsetof(bitReader{}.value) != 24 ||
		unsafe.Offsetof(bitReader{}.cursor) != 32 ||
		unsafe.Offsetof(bitReader{}.bitsRead) != 40 {
		t.Fatalf("bitReader layout mismatch: size=%d offs=%d,%d,%d", unsafe.Sizeof(bitReader{}),
			unsafe.Offsetof(bitReader{}.value), unsafe.Offsetof(bitReader{}.cursor), unsafe.Offsetof(bitReader{}.bitsRead))
	}
	if unsafe.Offsetof(sequenceDecs{}.prevOffset) != 144 || unsafe.Offsetof(sequenceDecs{}.seqSize) != 256 {
		t.Fatalf("sequenceDecs layout mismatch: prevOffset=%d seqSize=%d",
			unsafe.Offsetof(sequenceDecs{}.prevOffset), unsafe.Offsetof(sequenceDecs{}.seqSize))
	}
	offs := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"llTable", unsafe.Offsetof(decodeSyncAsmContext{}.llTable), 0},
		{"mlTable", unsafe.Offsetof(decodeSyncAsmContext{}.mlTable), 24},
		{"ofTable", unsafe.Offsetof(decodeSyncAsmContext{}.ofTable), 48},
		{"llState", unsafe.Offsetof(decodeSyncAsmContext{}.llState), 72},
		{"mlState", unsafe.Offsetof(decodeSyncAsmContext{}.mlState), 80},
		{"ofState", unsafe.Offsetof(decodeSyncAsmContext{}.ofState), 88},
		{"iteration", unsafe.Offsetof(decodeSyncAsmContext{}.iteration), 96},
		{"litRemain", unsafe.Offsetof(decodeSyncAsmContext{}.litRemain), 104},
		{"out", unsafe.Offsetof(decodeSyncAsmContext{}.out), 112},
		{"outPosition", unsafe.Offsetof(decodeSyncAsmContext{}.outPosition), 136},
		{"literals", unsafe.Offsetof(decodeSyncAsmContext{}.literals), 144},
		{"litPosition", unsafe.Offsetof(decodeSyncAsmContext{}.litPosition), 168},
		{"history", unsafe.Offsetof(decodeSyncAsmContext{}.history), 176},
		{"windowSize", unsafe.Offsetof(decodeSyncAsmContext{}.windowSize), 200},
		{"ll", unsafe.Offsetof(decodeSyncAsmContext{}.ll), 208},
		{"ml", unsafe.Offsetof(decodeSyncAsmContext{}.ml), 216},
		{"mo", unsafe.Offsetof(decodeSyncAsmContext{}.mo), 224},
	}
	for _, o := range offs {
		if o.got != o.want {
			t.Fatalf("decodeSyncAsmContext.%s offset = %d, want %d", o.name, o.got, o.want)
		}
	}
}

// asmFill reproduces the asm bitreader fill exactly (in.ptr+cursor window,
// reloading value=LE64(in[cursor:]) and masking bitsRead to 3 bits).
func asmFill(br *bitReader, in []byte) bool {
	if br.cursor >= 8 {
		n := int(br.bitsRead >> 3)
		br.cursor -= n
		br.value = binary.LittleEndian.Uint64(in[br.cursor:])
		br.bitsRead &= 7
		return false
	}
	for {
		if br.cursor <= 0 {
			return br.bitsRead > 64
		}
		if br.bitsRead <= 7 {
			return false
		}
		br.cursor--
		br.value = br.value<<8 | uint64(in[br.cursor])
		br.bitsRead -= 8
	}
}

// asmGetExtra mirrors the asm extra-bits extraction for state.addBits.
func asmGetExtra(br *bitReader, addBits uint8) uint64 {
	x := br.value << (br.bitsRead & 63)
	x >>= 1
	v := x >> ((63 - addBits) & 63)
	br.bitsRead += addBits
	return v
}

// asmGetStateBits mirrors the asm nbBits extraction used for state updates.
func asmGetStateBits(br *bitReader, nb uint8) uint64 {
	x := br.value << (br.bitsRead & 63)
	x >>= 1
	v := x >> ((63 - nb) & 63)
	br.bitsRead += nb
	return v
}

type mirrorOut struct {
	code  int
	out   []byte
	s     sequenceDecs
	br    bitReader
	ctx   decodeSyncAsmContext
}

// mirrorSync mirrors the sequenceDecs_decodeSync asm loop: bitreader fills,
// extra-bit order (offset, match length, literal length; the regular asm
// performs a second fill before literal length, the _56 variant does not),
// state updates (literal length, match length, offset, skipped on the last
// sequence), repeat-offset adjustment, error ordering/codes and the copy of
// literals and matches from history/current output.
func mirrorSync(s sequenceDecs, br bitReader, ctx decodeSyncAsmContext, out []byte, literals, history []byte, opts asmOpts) mirrorOut {
	in := br.in
	outCap := cap(ctx.out)
	outPos := ctx.outPosition
	litPos := 0
	ofState, mlState, llState := ctx.ofState, ctx.mlState, ctx.llState
	iteration := ctx.iteration
	prev := s.prevOffset
	for {
		if asmFill(&br, in) {
			return mirrorOut{code: errorOverread, out: out, s: s, br: br, ctx: ctx}
		}
		addOf := uint8(ofState >> 8)
		mo := int(uint32(ofState>>32)) + int(asmGetExtra(&br, addOf))
		addMl := uint8(mlState >> 8)
		ml := int(uint32(mlState>>32)) + int(asmGetExtra(&br, addMl))
		if opts.secondFill {
			if asmFill(&br, in) {
				return mirrorOut{code: errorOverread, out: out, s: s, br: br, ctx: ctx}
			}
		}
		addLl := uint8(llState >> 8)
		ll := int(uint32(llState>>32)) + int(asmGetExtra(&br, addLl))
		if iteration != 0 {
			// Update literal length state.
			nb := uint8(llState)
			idx := (uint32(llState) >> 16 & 0xffff) + uint32(asmGetStateBits(&br, nb))
			llState = uint64(ctx.llTable[idx])
			// Update match length state.
			nb = uint8(mlState)
			idx = (uint32(mlState) >> 16 & 0xffff) + uint32(asmGetStateBits(&br, nb))
			mlState = uint64(ctx.mlTable[idx])
			// Update offset state.
			nb = uint8(ofState)
			idx = (uint32(ofState) >> 16 & 0xffff) + uint32(asmGetStateBits(&br, nb))
			ofState = uint64(ctx.ofTable[idx])
		}
		// Adjust offset.
		if addOf > 1 {
			prev[2] = prev[1]
			prev[1] = prev[0]
			prev[0] = mo
		} else {
			if ll == 0 {
				mo++
			}
			if mo == 0 {
				mo = prev[0]
			} else {
				var temp int
				switch mo {
				case 1:
					temp = prev[1]
				case 2:
					temp = prev[2]
				default:
					temp = prev[0] - 1
				}
				if opts.clampTempZero && temp == 0 {
					temp = 1
				}
				if mo != 1 {
					prev[2] = prev[1]
				}
				prev[1] = prev[0]
				prev[0] = temp
				mo = temp
			}
		}
		ctx.litRemain -= ll
		if ctx.litRemain < 0 {
			ctx.ll = ll
			s.prevOffset = prev
			return mirrorOut{code: errorNotEnoughLiterals, out: out, s: s, br: br, ctx: ctx}
		}
		if ml > maxMatchLen {
			ctx.ml = ml
			s.prevOffset = prev
			return mirrorOut{code: errorMatchLenTooBig, out: out, s: s, br: br, ctx: ctx}
		}
		if mo == 0 && ml != 0 {
			ctx.ml = ml
			s.prevOffset = prev
			return mirrorOut{code: errorMatchLenOfsMismatch, out: out, s: s, br: br, ctx: ctx}
		}
		if outPos+ll+ml+opts.slack > outCap {
			ctx.ll = ll
			ctx.ml = ml
			ctx.outPosition = outPos
			s.prevOffset = prev
			return mirrorOut{code: errorNotEnoughSpace, out: out, s: s, br: br, ctx: ctx}
		}
		// Copy literals (asm copies 16 bytes; only ll bytes are logical).
		for i := 0; i < ll; i++ {
			out[outPos+i] = literals[litPos+i]
		}
		litPos += ll
		outPos += ll
		// Match offset bounds.
		if mo > outPos+len(history) || mo > ctx.windowSize {
			ctx.mo = mo
			ctx.outPosition = outPos
			s.prevOffset = prev
			return mirrorOut{code: errorMatchOffTooBig, out: out, s: s, br: br, ctx: ctx}
		}
		// Copy match bytes (may span history then current output, and overlap).
		for i := 0; i < ml; i++ {
			src := outPos - mo + i
			if src < 0 {
				out[outPos+i] = history[len(history)+src]
			} else {
				out[outPos+i] = out[src]
			}
		}
		outPos += ml
		if iteration == 0 {
			break
		}
		iteration--
	}
	s.prevOffset = prev
	s.seqSize += outPos - ctx.outPosition
	ctx.outPosition = outPos
	ctx.litPosition = litPos
	return mirrorOut{code: noError, out: out, s: s, br: br, ctx: ctx}
}

type seqCase struct {
	name      string
	iter      int
	llSym     decSymbol
	mlSym     decSymbol
	ofSym     decSymbol
	history   []byte
	literals  []byte
	window    int
	outPos    int
	outLen    int
	prevOff   [3]int
	in        []byte
	br        bitReader
}

func makeBR(in []byte, bitsRead uint8) bitReader {
	cursor := len(in) - 8
	if cursor < 0 {
		cursor = 0
	}
	var value uint64
	if cursor+8 <= len(in) {
		value = binary.LittleEndian.Uint64(in[cursor:])
	}
	return bitReader{in: in, value: value, cursor: cursor, bitsRead: bitsRead}
}

func uniformTable(sym decSymbol, n int) []decSymbol {
	tbl := make([]decSymbol, n)
	for i := range tbl {
		tbl[i] = sym
	}
	return tbl
}

// runSeqCase runs target and mirror on one scenario and compares the error
// code, decoded output, bitreader state, context updates and prev offsets.
func runSeqCase(t *testing.T, name string, fn func(*sequenceDecs, *bitReader, *decodeSyncAsmContext) int, opts asmOpts, c seqCase) {
	llT := uniformTable(c.llSym, maxTablesize)
	mlT := uniformTable(c.mlSym, maxTablesize)
	ofT := uniformTable(c.ofSym, maxTablesize)
	outLen := c.outLen
	if outLen == 0 {
		outLen = len(c.literals) + 256
	}
	mkCtx := func(out []byte) decodeSyncAsmContext {
		return decodeSyncAsmContext{
			llTable: llT, mlTable: mlT, ofTable: ofT,
			llState:     uint64(c.llSym),
			mlState:     uint64(c.mlSym),
			ofState:     uint64(c.ofSym),
			iteration:   c.iter,
			litRemain:   len(c.literals),
			out:         out[:len(out):cap(out)],
			outPosition: c.outPos,
			literals:    c.literals,
			history:     c.history,
			windowSize:  c.window,
		}
	}
	outAsm := make([]byte, outLen)
	for i := range outAsm {
		outAsm[i] = 0xCC
	}
	outRef := make([]byte, outLen)
	copy(outRef, outAsm)
	ctxAsm := mkCtx(outAsm)
	ctxRef := mkCtx(outRef)
	brAsm := c.br
	brRef := c.br
	sAsm := sequenceDecs{prevOffset: c.prevOff, seqSize: 0, windowSize: c.window}
	sRef := sequenceDecs{prevOffset: c.prevOff, seqSize: 0, windowSize: c.window}

	codeAsm := fn(&sAsm, &brAsm, &ctxAsm)
	res := mirrorSync(sRef, brRef, ctxRef, outRef, c.literals, c.history, opts)
	if codeAsm != res.code {
		t.Fatalf("%s: code = %d, want %d (ctx ll/ml/mo=%d/%d/%d prev=%v br=%#x/%d/%d brRef=%#x/%d/%d)", name, codeAsm, res.code, ctxAsm.ll, ctxAsm.ml, ctxAsm.mo, sAsm.prevOffset, brAsm.value, brAsm.cursor, brAsm.bitsRead, brRef.value, brRef.cursor, brRef.bitsRead)
	}
	if codeAsm == noError {
		for i := 0; i < ctxAsm.outPosition; i++ {
			if outAsm[i] != outRef[i] {
				t.Fatalf("%s: out[%d] = %#x, want %#x (outPos=%d lit=%x asm=%x ref=%x)", name, i, outAsm[i], outRef[i], ctxAsm.outPosition, c.literals, outAsm[:ctxAsm.outPosition], outRef[:res.ctx.outPosition])
			}
		}
		if ctxAsm.outPosition != res.ctx.outPosition || ctxAsm.litPosition != res.ctx.litPosition {
			t.Fatalf("%s: outPosition=%d litPosition=%d want %d/%d", name, ctxAsm.outPosition, ctxAsm.litPosition, res.ctx.outPosition, res.ctx.litPosition)
		}
		if sAsm.seqSize != res.s.seqSize {
			t.Fatalf("%s: seqSize = %d, want %d", name, sAsm.seqSize, res.s.seqSize)
		}
		if brAsm.value != res.br.value || brAsm.cursor != res.br.cursor || brAsm.bitsRead != res.br.bitsRead {
			t.Fatalf("%s: br state = (%#x,%d,%d) want (%#x,%d,%d)", name,
				brAsm.value, brAsm.cursor, brAsm.bitsRead, res.br.value, res.br.cursor, res.br.bitsRead)
		}
	}
	if ctxAsm.ll != res.ctx.ll || ctxAsm.ml != res.ctx.ml || ctxAsm.mo != res.ctx.mo {
		t.Fatalf("%s: ctx ll/ml/mo = %d/%d/%d want %d/%d/%d", name, ctxAsm.ll, ctxAsm.ml, ctxAsm.mo, res.ctx.ll, res.ctx.ml, res.ctx.mo)
	}
	if ctxAsm.litRemain != res.ctx.litRemain || ctxAsm.outPosition != res.ctx.outPosition {
		t.Fatalf("%s: ctx litRemain/outPosition = %d/%d want %d/%d", name, ctxAsm.litRemain, ctxAsm.outPosition, res.ctx.litRemain, res.ctx.outPosition)
	}
	if sAsm.prevOffset != res.s.prevOffset {
		t.Fatalf("%s: prevOffset = %v, want %v", name, sAsm.prevOffset, res.s.prevOffset)
	}
}

// TestSeqDecSets checks the ctx/s fields after a successful run and the
// independent decoded content for a known sequence layout.
func runSeqKnown(t *testing.T, fn func(*sequenceDecs, *bitReader, *decodeSyncAsmContext) int, opts asmOpts) {
	rng := rand.New(rand.NewSource(2837401))
	in := make([]byte, 64)
	rng.Read(in)
	literals := make([]byte, 16)
	rng.Read(literals)
	history := make([]byte, 16)
	for i := range history {
		history[i] = byte(0xE0 + i)
	}
	// Uniform tables: ll=2, ml=3, mo=4 (normal offset path, addBits=0).
	llSym := symT(6, 0, 0, 2)
	mlSym := symT(6, 0, 0, 3)
	ofSym := symT(6, 0, 0, 0)
	for _, outPos := range []int{0, 8} {
		lit := make([]byte, 16)
		copy(lit, literals)
		outLen := outPos + 200
		out := make([]byte, outLen)
		for i := range out {
			out[i] = 0xAB
		}
		ctx := decodeSyncAsmContext{
			llTable: uniformTable(llSym, maxTablesize),
			mlTable: uniformTable(mlSym, maxTablesize),
			ofTable: uniformTable(ofSym, maxTablesize),
			llState: uint64(llSym), mlState: uint64(mlSym), ofState: uint64(ofSym),
			iteration: 3, litRemain: len(lit),
			out: out[:outLen:outLen], outPosition: outPos, literals: lit,
			history: history, windowSize: 64,
		}
		br := makeBR(in, 1)
		s := sequenceDecs{prevOffset: [3]int{3, 4, 5}, windowSize: 64}
		code := fn(&s, &br, &ctx)
		if code != noError {
			t.Fatalf("outPos=%d: code=%d want 0", outPos, code)
		}
		// Independent expectation: 4 sequences of (ll=2, ml=3, mo=4).
		brRef := makeBR(in, 1)
		outRef := make([]byte, outLen)
		copy(outRef, out)
		res := mirrorSync(sequenceDecs{prevOffset: [3]int{3, 4, 5}, windowSize: 64}, brRef, decodeSyncAsmContext{
			llTable: uniformTable(llSym, maxTablesize), mlTable: uniformTable(mlSym, maxTablesize), ofTable: uniformTable(ofSym, maxTablesize),
			llState: uint64(llSym), mlState: uint64(mlSym), ofState: uint64(ofSym),
			iteration: 3, litRemain: len(lit), out: outRef[:outLen:outLen], outPosition: outPos,
			literals: lit, history: history, windowSize: 64,
		}, outRef, lit, history, opts)
		if res.code != noError {
			t.Fatalf("mirror code=%d", res.code)
		}
		if ctx.outPosition != outPos+4*(2+3) {
			t.Fatalf("outPos=%d: ctx.outPosition = %d, want %d", outPos, ctx.outPosition, outPos+20)
		}
		if ctx.litPosition != 8 {
			t.Fatalf("outPos=%d: ctx.litPosition = %d, want 8", outPos, ctx.litPosition)
		}
		if ctx.litRemain != len(lit)-8 {
			t.Fatalf("outPos=%d: ctx.litRemain = %d, want %d", outPos, ctx.litRemain, len(lit)-8)
		}
		if s.seqSize != 20 {
			t.Fatalf("outPos=%d: s.seqSize = %d, want 20", outPos, s.seqSize)
		}
		if s.prevOffset != [3]int{3, 4, 5} {
			t.Fatalf("outPos=%d: prevOffset = %v, want [3 4 5]", outPos, s.prevOffset)
		}
		// Prefix before outPosition untouched; output equals mirror; repeated
		// sequence content: literals interleaved with matches from prior out.
		for i := 0; i < outPos; i++ {
			if out[i] != 0xAB {
				t.Fatalf("outPos=%d: prefix byte %d modified", outPos, i)
			}
		}
		for i := 0; i < ctx.outPosition; i++ {
			if out[i] != outRef[i] {
				t.Fatalf("outPos=%d: out[%d]=%#x want %#x", outPos, i, out[i], outRef[i])
			}
		}
		// Explicit first-sequence expectation: 2 literals, then a 3-byte match
		// with repeat offset 3. With outPos=0 the match takes hist[15], lit[0],
		// lit[1]; with outPos=8 it takes out[7]=0xAB, lit[0], lit[1].
		if outPos == 0 {
			want := []byte{lit[0], lit[1], history[15], lit[0], lit[1]}
			for i, w := range want {
				if out[i] != w {
					t.Fatalf("outPos=0: out[%d]=%#x want %#x", i, out[i], w)
				}
			}
		} else {
			want := []byte{lit[0], lit[1], 0xAB, lit[0], lit[1]}
			for i, w := range want {
				if out[outPos+i] != w {
					t.Fatalf("outPos=8: out[%d]=%#x want %#x", outPos+i, out[outPos+i], w)
				}
			}
		}
	}
}

func runSeqErrors(t *testing.T, fn func(*sequenceDecs, *bitReader, *decodeSyncAsmContext) int, opts asmOpts) {
	rng := rand.New(rand.NewSource(77))
	in := make([]byte, 64)
	rng.Read(in)
	lit := make([]byte, 8)
	rng.Read(lit)
	hist := make([]byte, 8)
	rng.Read(hist)
	llOk := symT(6, 0, 0, 1)
	mlOk := symT(6, 0, 0, 3)
	ofNew := symT(6, 0, 0, 4)
	// error 4: literal length exceeds litRemain.
	runSeqCase(t, "err4", fn, opts, seqCase{
		llSym: symT(6, 0, 0, 9), mlSym: mlOk, ofSym: symT(6, 2, 0, 4),
		literals: lit, history: hist, window: 64, outLen: 256,
		prevOff: [3]int{3, 4, 5}, in: in, br: makeBR(in, 1),
	})
	// error 2: match length > maxMatchLen.
	runSeqCase(t, "err2", fn, opts, seqCase{
		llSym: llOk, mlSym: symT(6, 0, 0, maxMatchLen+1), ofSym: symT(6, 2, 0, 4),
		literals: lit, history: hist, window: 64, outLen: 4096,
		prevOff: [3]int{3, 4, 5}, in: in, br: makeBR(in, 1),
	})
	// error 1: mo == 0 && ml > 0 (prevOffset[0] == 0 keeps mo at 0).
	runSeqCase(t, "err1", fn, opts, seqCase{
		llSym: llOk, mlSym: mlOk, ofSym: symT(6, 0, 0, 0),
		literals: lit, history: hist, window: 64, outLen: 256,
		prevOff: [3]int{0, 4, 5}, in: in, br: makeBR(in, 1),
	})
	// error 3: match offset > windowSize.
	runSeqCase(t, "err3-window", fn, opts, seqCase{
		llSym: llOk, mlSym: mlOk, ofSym: symT(6, 2, 0, 100),
		literals: lit, history: hist, window: 8, outLen: 256,
		prevOff: [3]int{3, 4, 5}, in: in, br: makeBR(in, 1),
	})
	// error 3: match offset > outPosition+len(history).
	runSeqCase(t, "err3-hist", fn, opts, seqCase{
		llSym: llOk, mlSym: mlOk, ofSym: symT(6, 2, 0, 40),
		literals: lit, history: hist, window: 1000, outLen: 256,
		prevOff: [3]int{3, 4, 5}, in: in, br: makeBR(in, 1),
	})
	// error 5: output capacity too small.
	runSeqCase(t, "err5", fn, opts, seqCase{
		llSym: llOk, mlSym: mlOk, ofSym: symT(6, 2, 0, 4),
		literals: lit, history: hist, window: 64, outLen: 19,
		prevOff: [3]int{3, 4, 5}, in: in, br: makeBR(in, 1),
	})
	// error 6: overread with empty cursor and bitsRead > 64.
	runSeqCase(t, "err6", fn, opts, seqCase{
		llSym: llOk, mlSym: mlOk, ofSym: ofNew,
		literals: lit, history: hist, window: 64, outLen: 256,
		prevOff: [3]int{3, 4, 5}, in: in,
		br: bitReader{in: in, cursor: 0, value: 0, bitsRead: 71},
	})
}

func runSeqScenarios(t *testing.T, fn func(*sequenceDecs, *bitReader, *decodeSyncAsmContext) int, opts asmOpts) {
	rng := rand.New(rand.NewSource(4242))
	newCase := func(name string, iter int, llBase, mlBase, ofBase uint32, ofAdd uint8, outPos int) seqCase {
		in := make([]byte, 64)
		rng.Read(in)
		lit := make([]byte, 16)
		rng.Read(lit)
		hist := make([]byte, 16)
		rng.Read(hist)
		return seqCase{
			name: name, iter: iter,
			llSym: symT(6, 0, 0, llBase), mlSym: symT(6, 0, 0, mlBase),
			ofSym: symT(6, ofAdd, 0, ofBase),
			literals: lit, history: hist, window: 128,
			outPos: outPos, outLen: outPos + 512,
			prevOff: [3]int{5, 6, 7}, in: in, br: makeBR(in, 1),
		}
	}
	runSeqCase(t, "normal-4seq", fn, opts, newCase("normal-4seq", 3, 2, 3, 4, 2, 0))
	runSeqCase(t, "normal-prefix", fn, opts, func() seqCase {
		c := newCase("normal-prefix", 3, 2, 3, 4, 2, 8)
		return c
	}())
	runSeqCase(t, "single-seq", fn, opts, newCase("single-seq", 0, 2, 3, 4, 2, 0))
	runSeqCase(t, "two-seq", fn, opts, newCase("two-seq", 1, 2, 3, 4, 2, 0))
	// Repeat offset path with ll > 0: mo decodes 0 -> prev0 stays.
	runSeqCase(t, "repeat-prev0", fn, opts, func() seqCase {
		c := newCase("repeat-prev0", 2, 1, 3, 0, 0, 0)
		c.prevOff = [3]int{3, 4, 5}
		return c
	}())
	// ll == 0: offset value 0/1 becomes prev1/prev2 (addBits=1).
	runSeqCase(t, "ll0-repeat12", fn, opts, func() seqCase {
		c := newCase("ll0-repeat12", 3, 0, 3, 0, 1, 0)
		c.prevOff = [3]int{2, 3, 4}
		return c
	}())
	// ll == 0 with offset value 1/2 -> prev2/prev0-1 (covers mo==3).
	runSeqCase(t, "ll0-repeat23", fn, opts, func() seqCase {
		c := newCase("ll0-repeat23", 3, 0, 3, 1, 1, 0)
		c.prevOff = [3]int{4, 5, 6}
		return c
	}())
	// addBits=1 offset normal path (offset code 2/3 > 1).
	runSeqCase(t, "normal-extra", fn, opts, newCase("normal-extra", 4, 2, 3, 5, 2, 0))
	// repeat code 3 with prev0 == 1: temp = prev0-1 == 0; older asm versions
	// clamp temp to 1 while the newer generator leaves 0 (-> error 1).
	runSeqCase(t, "clamp-temp", fn, opts, func() seqCase {
		c := newCase("clamp-temp", 2, 2, 3, 3, 0, 0)
		c.prevOff = [3]int{1, 2, 3}
		return c
	}())
}

func benchSeqDec(b *testing.B, fn func(*sequenceDecs, *bitReader, *decodeSyncAsmContext) int, opts asmOpts) {
	rng := rand.New(rand.NewSource(1))
	in := make([]byte, 64)
	rng.Read(in)
	lit := make([]byte, 32)
	rng.Read(lit)
	hist := make([]byte, 32)
	rng.Read(hist)
	llSym := symT(6, 0, 0, 2)
	mlSym := symT(6, 0, 0, 3)
	ofSym := symT(6, 2, 0, 4)
	llT := uniformTable(llSym, maxTablesize)
	mlT := uniformTable(mlSym, maxTablesize)
	ofT := uniformTable(ofSym, maxTablesize)
	baseCtx := decodeSyncAsmContext{
		llTable: llT, mlTable: mlT, ofTable: ofT,
		llState: uint64(llSym), mlState: uint64(mlSym), ofState: uint64(ofSym),
		iteration: 3, litRemain: len(lit), outPosition: 0,
		literals: lit, history: hist, windowSize: 128,
	}
	br0 := makeBR(in, 1)
	// Expected final state for one call, computed once with the independent
	// mirror, and checked outside the timed region.
	expOut := make([]byte, 256)
	expCtx := baseCtx
	expCtx.out = expOut[:256:256]
	expRes := mirrorSync(sequenceDecs{prevOffset: [3]int{5, 6, 7}, windowSize: 128}, br0, expCtx, expOut, lit, hist, opts)
	if expRes.code != noError {
		b.Fatalf("mirror decodeSync returned %d", expRes.code)
	}
	const batch = 256
	type benchItem struct {
		s   sequenceDecs
		br  bitReader
		ctx decodeSyncAsmContext
		out []byte
	}
	items := make([]benchItem, batch)
	reset := func(it *benchItem) {
		if it.out == nil {
			it.out = make([]byte, 256)
		} else {
			for j := range it.out {
				it.out[j] = 0
			}
		}
		it.s = sequenceDecs{prevOffset: [3]int{5, 6, 7}, windowSize: 128}
		it.br = br0
		it.ctx = baseCtx
		it.ctx.out = it.out[:256:256]
	}
	validate := func(it *benchItem) bool {
		if it.s.seqSize != 20 || it.ctx.outPosition != 20 || it.ctx.litPosition != 8 {
			return false
		}
		if it.ctx.litRemain != len(lit)-8 || it.s.prevOffset != expRes.s.prevOffset {
			return false
		}
		if it.br.value != expRes.br.value || it.br.cursor != expRes.br.cursor || it.br.bitsRead != expRes.br.bitsRead {
			return false
		}
		for j := 0; j < expRes.ctx.outPosition; j++ {
			if it.out[j] != expOut[j] {
				return false
			}
		}
		return true
	}
	validateBatch := func() {
		for j := range items {
			if items[j].ctx.outPosition == 0 && items[j].s.seqSize == 0 {
				continue // never executed or already reset
			}
			if !validate(&items[j]) {
				b.Fatalf("benchmark final state wrong at item %d: seqSize=%d outPosition=%d litPosition=%d litRemain=%d prev=%v br=(%#x,%d,%d)",
					j, items[j].s.seqSize, items[j].ctx.outPosition, items[j].ctx.litPosition, items[j].ctx.litRemain, items[j].s.prevOffset,
					items[j].br.value, items[j].br.cursor, items[j].br.bitsRead)
			}
		}
	}
	for i := range items {
		reset(&items[i])
	}
	idx := 0
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if idx == len(items) {
			// Reset a whole batch outside the timed region so every call
			// receives an equivalent initial input state without paying for
			// state setup inside the measured loop.
			b.StopTimer()
			validateBatch()
			for j := range items {
				reset(&items[j])
			}
			idx = 0
			b.StartTimer()
		}
		it := &items[idx]
		if code := fn(&it.s, &it.br, &it.ctx); code != noError {
			b.Fatalf("decodeSync returned %d", code)
		}
		idx++
	}
	b.StopTimer()
	validateBatch()
}

// runSeqDecSuite runs the layout assertions, decodeSync scenarios, known
// content checks and all error-code paths for one asm implementation.
func runSeqDecSuite(t *testing.T, fn func(*sequenceDecs, *bitReader, *decodeSyncAsmContext) int, opts asmOpts) {
	t.Helper()
	TestSeqDecLayout(t)
	runSeqScenarios(t, fn, opts)
	runSeqKnown(t, fn, opts)
	runSeqErrors(t, fn, opts)
}
