package zstd

import (
	"errors"
	"fmt"
	"math/bits"
	"reflect"
	"testing"
	"unsafe"
)

// Layout the slices depend on, copied from klauspost/compress zstd
// (fse_decoder.go, fse_decoder_asm.go, fse_predefined.go). The assembly reads
// symbolLen at offset 4096 and actualTableLog at 4098 of *fseDecoder, and the
// context fields at 0/8/16/24 with the error parameters at 32/40; TestLayout
// pins those offsets.

const (
	maxTableLog           = 9
	maxTablesize          = 1 << maxTableLog
	maxTableMask          = maxTablesize - 1
	maxSymbolValue        = 255
	maxMatchLengthSymbol  = 52
	errorCorruptedCounter = 1
	errorNewStateTooBig   = 2
)

type decSymbol uint64

func newDecSymbol(nbits, addBits uint8, newState uint16, baseline uint32) decSymbol {
	return decSymbol(nbits) | (decSymbol(addBits) << 8) | (decSymbol(newState) << 16) | (decSymbol(baseline) << 32)
}

func (d decSymbol) addBits() uint8 { return uint8(d >> 8) }

func (d *decSymbol) setAddBits(addBits uint8) {
	const mask = 0xffffffffffff00ff
	*d = (*d & mask) | (decSymbol(addBits) << 8)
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
	ext        *uint64

	errParam1 uint64
	errParam2 uint64
}

func tableStep(tableSize uint32) uint32 { return (tableSize >> 1) + (tableSize >> 3) + 3 }

func highBits(val uint32) uint32 { return uint32(bits.Len32(val) - 1) }

// buildDtableRef is the pure-Go reference from upstream
// fse_decoder_arm64_test.go / fse_decoder_generic.go.
func buildDtableRef(s *fseDecoder, ext *symbolExt) error {
	tableSize := uint32(1 << s.actualTableLog)
	highThreshold := tableSize - 1
	symbolNext := s.stateTable[:256]

	{
		for i, v := range s.norm[:s.symbolLen] {
			if v == -1 {
				s.dt[highThreshold].setAddBits(uint8(i))
				highThreshold--
				v = 1
			}
			symbolNext[i] = uint16(v)
		}
	}

	{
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
			return errors.New("corrupted input (position != 0)")
		}
	}

	{
		tableSize := uint16(1 << s.actualTableLog)
		for u, v := range s.dt[:tableSize] {
			symbol := v.addBits()
			nextState := symbolNext[symbol]
			symbolNext[symbol] = nextState + 1
			nBits := s.actualTableLog - byte(highBits(uint32(nextState)))
			newState := (nextState << nBits) - tableSize
			if newState > tableSize {
				return fmt.Errorf("newState (%d) outside table size (%d)", newState, tableSize)
			}
			s.dt[u&maxTableMask] = ext[symbol] | decSymbol(nBits) | decSymbol(newState)<<16
		}
	}
	return nil
}

// extTable is a deterministic stand-in for the predefined symbolExtX tables:
// addBits and baseline only, exactly the shape initPredefined builds.
func extTable() *symbolExt {
	var ext symbolExt
	for i := range ext {
		ext[i] = newDecSymbol(0, uint8(i%8+1), 0, uint32(i)*37+1)
	}
	return &ext
}

type fseCase struct {
	name     string
	mk       func() *fseDecoder
	wantCode int
}

func fseCases() []fseCase {
	return []fseCase{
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
			// The distribution does not add up to the table size, so the
			// spread cannot return to position 0.
			s := &fseDecoder{actualTableLog: 5, symbolLen: 2}
			s.norm[0], s.norm[1] = 30, 1
			return s
		}, errorCorruptedCounter},
	}
}

func newCtx(s *fseDecoder, ext *symbolExt) *buildDtableAsmContext {
	return &buildDtableAsmContext{
		stateTable: &s.stateTable[0],
		norm:       &s.norm[0],
		dt:         (*uint64)(&s.dt[0]),
		ext:        (*uint64)(&ext[0]),
	}
}

func TestLayout(t *testing.T) {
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
	var c buildDtableAsmContext
	for _, tc := range []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"stateTable", unsafe.Offsetof(c.stateTable), 0},
		{"norm", unsafe.Offsetof(c.norm), 8},
		{"dt", unsafe.Offsetof(c.dt), 16},
		{"ext", unsafe.Offsetof(c.ext), 24},
		{"errParam1", unsafe.Offsetof(c.errParam1), 32},
		{"errParam2", unsafe.Offsetof(c.errParam2), 40},
	} {
		if tc.got != tc.want {
			t.Fatalf("offsetof(%s) = %d, want %d", tc.name, tc.got, tc.want)
		}
	}
}

func TestBuildDtableAsmMatchesReference(t *testing.T) {
	ext := extTable()
	for _, tc := range fseCases() {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.mk()
			ctx := newCtx(got, ext)
			code := buildDtable_asm(got, ctx)

			want := tc.mk()
			refErr := buildDtableRef(want, ext)

			if refErr == nil && code != 0 {
				t.Fatalf("assembly returned %d, reference succeeded", code)
			}
			if refErr != nil && code == 0 {
				t.Fatalf("assembly returned 0, reference failed: %v", refErr)
			}
			if code != tc.wantCode {
				t.Fatalf("assembly returned %d, want %d (reference: %v)", code, tc.wantCode, refErr)
			}
			if code == errorCorruptedCounter && ctx.errParam1 == 0 {
				t.Fatalf("error code %d without a position in errParam1", code)
			}
			if code == errorNewStateTooBig && ctx.errParam2 == 0 {
				t.Fatalf("error code %d without a table size in errParam2", code)
			}
			if code != 0 {
				return
			}

			tableSize := 1 << got.actualTableLog
			if !reflect.DeepEqual(got.dt[:tableSize], want.dt[:tableSize]) {
				for i := range tableSize {
					if got.dt[i] != want.dt[i] {
						t.Fatalf("dt[%d]: assembly %#016x, reference %#016x", i, uint64(got.dt[i]), uint64(want.dt[i]))
					}
				}
			}
			if got.stateTable != want.stateTable {
				t.Fatalf("stateTable mismatch:\nassembly %v\nreference %v", got.stateTable, want.stateTable)
			}
		})
	}
}

func BenchmarkBuildDtableAsm(b *testing.B) {
	ext := extTable()
	s := fseCases()[0].mk()
	ctx := newCtx(s, ext)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := range s.dt {
			s.dt[j] = 0
		}
		for j := range s.stateTable {
			s.stateTable[j] = 0
		}
		if code := buildDtable_asm(s, ctx); code != 0 {
			b.Fatalf("buildDtable_asm returned %d", code)
		}
	}
}
