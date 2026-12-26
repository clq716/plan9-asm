package zstd

import (
	"math/bits"
	"reflect"
	"testing"
	"unsafe"
)

// Types and layout from the buildkit vendored klauspost/compress zstd
// (fse_decoder.go, fse_decoder_asm.go, fse_predefined.go). This is the older
// zstd layout: buildDtableAsmContext has only stateTable/norm/dt followed by
// errParam1 at offset 24 and errParam2 at offset 32 (no ext field), and
// decSymbol carries nbits/addBits/newState/baseline in one uint64.
const (
	maxTableLog           = 9
	maxTablesize          = 1 << maxTableLog
	maxTableMask          = maxTablesize - 1
	maxSymbolValue        = 255
	maxMatchLengthSymbol  = 52
	errorCorruptedNormalizedCounter = 1
	errorNewStateTooBig             = 2
	errorNewStateNoBits             = 3
)

type decSymbol uint64

func newDecSymbol(nbits, addBits uint8, newState uint16, baseline uint32) decSymbol {
	return decSymbol(nbits) | (decSymbol(addBits) << 8) | (decSymbol(newState) << 16) | (decSymbol(baseline) << 32)
}

func (d decSymbol) nbBits() uint8      { return uint8(d) }
func (d decSymbol) addBits() uint8     { return uint8(d >> 8) }
func (d decSymbol) newState() uint16   { return uint16(d >> 16) }
func (d decSymbol) baselineInt() int   { return int(d >> 32) }
func (d *decSymbol) setNBits(n uint8) {
	const mask = 0xffffffffffffff00
	*d = (*d & mask) | decSymbol(n)
}
func (d *decSymbol) setAddBits(addBits uint8) {
	const mask = 0xffffffffffff00ff
	*d = (*d & mask) | (decSymbol(addBits) << 8)
}
func (d *decSymbol) setNewState(state uint16) {
	const mask = 0xffffffff0000ffff
	*d = (*d & mask) | decSymbol(state)<<16
}
func (d *decSymbol) setExt(addBits uint8, baseline uint32) {
	const mask = 0xffff00ff
	*d = (*d & mask) | (decSymbol(addBits) << 8) | (decSymbol(baseline) << 32)
}

type symbolExt [maxMatchLengthSymbol + 1]decSymbol

type fseDecoder struct {
	dt             [maxTablesize]decSymbol
	symbolLen      uint16
	actualTableLog uint8
	maxBits        uint8

	stateTable [256]uint16
	norm       [maxSymbolValue + 1]int16
	preDefined bool
}

type buildDtableAsmContext struct {
	stateTable *uint16
	norm       *int16
	dt         *uint64

	errParam1 uint64
	errParam2 uint64
}

func tableStep(tableSize uint32) uint32 { return (tableSize >> 1) + (tableSize >> 3) + 3 }

func highBits(val uint32) uint32 { return uint32(bits.Len32(val) - 1) }

// refBuildDtable is the buildkit vendored pure-Go reference (fse_decoder_generic.go)
// with the same return codes/error parameters the assembly reports.
func refBuildDtable(s *fseDecoder) (code int, param1, param2 uint64) {
	tableSize := uint32(1 << s.actualTableLog)
	highThreshold := tableSize - 1
	symbolNext := s.stateTable[:256]

	for i, v := range s.norm[:s.symbolLen] {
		if v == -1 {
			s.dt[highThreshold].setAddBits(uint8(i))
			highThreshold--
			v = 1
		}
		symbolNext[i] = uint16(v)
	}

	tableMask := tableSize - 1
	step := tableStep(tableSize)
	position := uint32(0)
	for ss, v := range s.norm[:s.symbolLen] {
		for i := 0; i < int(v); i++ {
			s.dt[position].setAddBits(uint8(ss))
			for {
				position = (position + step) & tableMask
				if position <= highThreshold {
					break
				}
			}
		}
	}
	if position != 0 {
		return errorCorruptedNormalizedCounter, uint64(position), 0
	}

	tSize := uint16(1 << s.actualTableLog)
	for u, v := range s.dt[:tSize] {
		symbol := v.addBits()
		nextState := symbolNext[symbol]
		symbolNext[symbol] = nextState + 1
		nBits := s.actualTableLog - byte(highBits(uint32(nextState)))
		s.dt[u&maxTableMask].setNBits(nBits)
		newState := (nextState << nBits) - tSize
		if newState > tSize {
			return errorNewStateTooBig, uint64(newState), uint64(tSize)
		}
		if newState == uint16(u) && nBits == 0 {
			return errorNewStateNoBits, uint64(newState), uint64(u)
		}
		s.dt[u&maxTableMask].setNewState(newState)
	}
	return 0, 0, 0
}

func newCtx(s *fseDecoder) *buildDtableAsmContext {
	return &buildDtableAsmContext{
		stateTable: &s.stateTable[0],
		norm:       &s.norm[0],
		dt:         (*uint64)(&s.dt[0]),
	}
}

func TestBuildDtableAsm(t *testing.T) {
	// --- layout assertions ---
	{
		var s fseDecoder
		if got := unsafe.Sizeof(s.dt); got != 4096 {
			t.Fatalf("sizeof(dt) = %d, want 4096", got)
		}
		if got := unsafe.Offsetof(s.symbolLen); got != 4096 {
			t.Fatalf("offsetof(symbolLen) = %d, want 4096", got)
		}
		if got := unsafe.Offsetof(s.actualTableLog); got != 4098 {
			t.Fatalf("offsetof(actualTableLog) = %d, want 4098", got)
		}
		if got := unsafe.Offsetof(s.maxBits); got != 4099 {
			t.Fatalf("offsetof(maxBits) = %d, want 4099", got)
		}
		if got := unsafe.Offsetof(s.stateTable); got != 4100 {
			t.Fatalf("offsetof(stateTable) = %d, want 4100", got)
		}
		if got := unsafe.Offsetof(s.norm); got != 4612 {
			t.Fatalf("offsetof(norm) = %d, want 4612", got)
		}
		var c buildDtableAsmContext
		for _, tc := range []struct {
			name string
			got  uintptr
			want uintptr
		}{
			{"stateTable", unsafe.Offsetof(c.stateTable), 0},
			{"norm", unsafe.Offsetof(c.norm), 8},
			{"dt", unsafe.Offsetof(c.dt), 16},
			{"errParam1", unsafe.Offsetof(c.errParam1), 24},
			{"errParam2", unsafe.Offsetof(c.errParam2), 32},
		} {
			if tc.got != tc.want {
				t.Fatalf("offsetof(%s) = %d, want %d", tc.name, tc.got, tc.want)
			}
		}
		if got := unsafe.Sizeof(c); got != 40 {
			t.Fatalf("sizeof(buildDtableAsmContext) = %d, want 40", got)
		}
	}

	type tc struct {
		name     string
		mk       func() *fseDecoder
		wantCode int
	}
	cases := []tc{
		{"litLength", func() *fseDecoder {
			s := &fseDecoder{actualTableLog: 6, symbolLen: 36}
			copy(s.norm[:], []int16{4, 3, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 1, 1, 1,
				2, 2, 2, 2, 2, 2, 2, 2, 2, 3, 2, 1, 1, 1, 1, 1,
				-1, -1, -1, -1})
			return s
		}, 0},
		{"offset", func() *fseDecoder {
			s := &fseDecoder{actualTableLog: 5, symbolLen: 29}
			copy(s.norm[:], []int16{
				1, 1, 1, 1, 1, 1, 2, 2, 2, 1, 1, 1, 1, 1, 1, 1,
				1, 1, 1, 1, 1, 1, 1, 1, -1, -1, -1, -1, -1})
			return s
		}, 0},
		{"matchLength", func() *fseDecoder {
			s := &fseDecoder{actualTableLog: 6, symbolLen: 53}
			copy(s.norm[:], []int16{
				1, 4, 3, 2, 2, 2, 2, 2, 2, 1, 1, 1, 1, 1, 1, 1,
				1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
				1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, -1, -1,
				-1, -1, -1, -1, -1, -1, -1})
			return s
		}, 0},
		{"uniform", func() *fseDecoder {
			s := &fseDecoder{actualTableLog: 5, symbolLen: 16}
			for i := range s.norm[:16] {
				s.norm[i] = 2
			}
			return s
		}, 0},
		{"corruptedCounter", func() *fseDecoder {
			s := &fseDecoder{actualTableLog: 5, symbolLen: 2}
			s.norm[0], s.norm[1] = 30, 1
			return s
		}, errorCorruptedNormalizedCounter},
		{"singleSymbolNoBits", func() *fseDecoder {
			s := &fseDecoder{actualTableLog: 5, symbolLen: 1}
			s.norm[0] = 32
			return s
		}, errorNewStateNoBits},
		{"singleSymbolTableLog9", func() *fseDecoder {
			s := &fseDecoder{actualTableLog: 9, symbolLen: 1}
			s.norm[0] = 512
			return s
		}, errorNewStateNoBits},
		{"lowProbAll", func() *fseDecoder {
			s := &fseDecoder{actualTableLog: 5, symbolLen: 32}
			for i := range s.norm[:32] {
				s.norm[i] = -1
			}
			return s
		}, 0},
	}

	checkCase := func(t *testing.T, name string, mk func() *fseDecoder, wantCode int) {
		t.Helper()
		got := mk()
		ctx := newCtx(got)
		code := buildDtable_asm(got, ctx)

		want := mk()
		wantCodeRef, wantP1, wantP2 := refBuildDtable(want)
		if code != wantCode || code != wantCodeRef {
			t.Fatalf("%s: asm code = %d, want %d (reference %d)", name, code, wantCode, wantCodeRef)
		}
		if code != 0 {
			if code == errorCorruptedNormalizedCounter && ctx.errParam1 == 0 {
				t.Fatalf("%s: error code %d without errParam1 position", name, code)
			}
			if ctx.errParam1 != wantP1 || ctx.errParam2 != wantP2 {
				t.Fatalf("%s: error params = (%d,%d), want (%d,%d)", name, ctx.errParam1, ctx.errParam2, wantP1, wantP2)
			}
			return
		}
		tableSize := 1 << got.actualTableLog
		if !reflect.DeepEqual(got.dt[:tableSize], want.dt[:tableSize]) {
			for i := range tableSize {
				if got.dt[i] != want.dt[i] {
					t.Fatalf("%s: dt[%d] = %#016x, want %#016x", name, i, uint64(got.dt[i]), uint64(want.dt[i]))
				}
			}
		}
		if got.stateTable != want.stateTable {
			t.Fatalf("%s: stateTable mismatch", name)
		}
		// Verify table entry fields explicitly for the first few entries.
		for i := 0; i < tableSize; i++ {
			d := got.dt[i]
			if int(d.nbBits()) > int(got.actualTableLog) || int(d.addBits()) >= int(got.symbolLen) || int(d.newState()) >= tableSize {
				t.Fatalf("%s: dt[%d] field out of range: nbBits=%d addBits=%d newState=%d", name, i, d.nbBits(), d.addBits(), d.newState())
			}
			if int(d.addBits()) >= int(got.symbolLen) {
				t.Fatalf("%s: dt[%d] symbol %d outside symbolLen %d", name, i, d.addBits(), got.symbolLen)
			}
		}
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { checkCase(t, c.name, c.mk, c.wantCode) })
	}

	// Deterministic random valid distributions for tableLog 5..9.
	rng := newLCG(0xf5e)
	for _, tableLog := range []int{5, 6, 7, 8, 9} {
		T := 1 << tableLog
		for trial := 0; trial < 20; trial++ {
			n := 2 + int(rng.next()%uint64(12))
			norm := make([]int16, n)
			rem := T
			for i := 0; i < n-1; i++ {
				maxv := rem - (n - 1 - i)
				if maxv < 1 {
					maxv = 1
				}
				v := 1 + int(rng.next()%uint64(maxv))
				norm[i] = int16(v)
				rem -= v
			}
			norm[n-1] = int16(rem)
			// randomly turn some 1s into -1
			for i := range norm {
				if norm[i] == 1 && rng.next()%2 == 0 {
					norm[i] = -1
				}
			}
			name := "random"
			mk := func() *fseDecoder {
				s := &fseDecoder{actualTableLog: uint8(tableLog), symbolLen: uint16(n)}
				copy(s.norm[:], norm)
				return s
			}
			want := mk()
			refCode, _, _ := refBuildDtable(want)
			checkCase(t, name, mk, refCode)
		}
	}
}

type lcg struct{ state uint64 }

func newLCG(seed uint64) *lcg { return &lcg{state: seed} }
func (l *lcg) next() uint64 {
	l.state = l.state*6364136223846793005 + 1442695040888963407
	return l.state >> 33
}

var sinkDtable decSymbol

func BenchmarkBuildDtableAsm(b *testing.B) {
	base := &fseDecoder{actualTableLog: 6, symbolLen: 36}
	copy(base.norm[:], []int16{4, 3, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 1, 1, 1,
		2, 2, 2, 2, 2, 2, 2, 2, 2, 3, 2, 1, 1, 1, 1, 1,
		-1, -1, -1, -1})
	// Preallocate a batch of identical fresh decoders and contexts so every
	// timed call sees the same zeroed dt/stateTable input state. The batch is
	// refreshed only between timed regions; the per-call reset cost is not
	// measured in ns/op.
	const batch = 256
	states := make([]fseDecoder, batch)
	ctxs := make([]buildDtableAsmContext, batch)
	for i := range states {
		states[i] = *base
		ctxs[i] = *newCtx(&states[i])
	}
	b.ResetTimer()
	idx := 0
	for n := 0; n < b.N; n++ {
		if idx == batch {
			b.StopTimer()
			for j := range states {
				states[j].dt = base.dt
				states[j].stateTable = base.stateTable
			}
			b.StartTimer()
			idx = 0
		}
		s := &states[idx]
		if code := buildDtable_asm(s, &ctxs[idx]); code != 0 {
			b.Fatalf("buildDtable_asm returned %d", code)
		}
		idx++
	}
	sinkDtable = states[0].dt[0]
}
