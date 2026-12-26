//go:build amd64 || arm64

package huff0

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math/bits"
	"os"
	"testing"
	"unsafe"
)

// Upstream structural mirrors (buildkit/psiphon vendored klauspost/compress huff0).
type dEntrySingle struct{ entry uint16 }

type bitReaderShifted struct {
	in       []byte
	off      uint
	value    uint64
	bitsRead uint8
}

const (
	tableLogMax   = 11
	fast8bSymbols = 7
)

func load64(b []byte, i int) uint64 { return binary.LittleEndian.Uint64(b[i : i+8]) }
func load32(b []byte, i int) uint32 { return binary.LittleEndian.Uint32(b[i : i+4]) }

func highBit32(val uint32) uint32 { return uint32(bits.Len32(val) - 1) }

// bitReaderShifted methods follow upstream bitreader.go (only the methods used
// by the Decompress4X asm-path context setup/restore are carried here).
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

// Upstream decompress4xContext, including the inner field at offset 96 added
// in the newer klauspost/compress used by buildkit and psiphon.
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
	inner    *byte
}

// parseTable implements the raw-weight branch of upstream huff0.ReadTable and
// builds the single-symbol decode table using the same rank allocation loop
// (upstream decompress.go ReadTable, lines ~130-175).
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

func loadSample(t testing.TB, name string) (comp, plain []byte) {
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

// buildCtx mirrors the context setup of upstream huff0.Decompress4X.
func buildCtx(t testing.TB, comp []byte, plainSize int, wantTableLog uint8) (*decompress4xContext, *[4]bitReaderShifted, []byte, []dEntrySingle) {
	t.Helper()
	tbl, tableLog, remain, err := parseTable(comp)
	if err != nil {
		t.Fatalf("parseTable: %v", err)
	}
	if tableLog != wantTableLog {
		t.Fatalf("sample tableLog=%d, want %d", tableLog, wantTableLog)
	}
	if len(remain) < 6+4 {
		t.Fatalf("stream too short after table: %d", len(remain))
	}
	dstEvery := (plainSize + 3) / 4
	out := make([]byte, plainSize)
	var brs [4]bitReaderShifted
	start := 6
	for i := 0; i < 3; i++ {
		length := int(remain[i*2]) | int(remain[i*2+1])<<8
		if start+length >= len(remain) {
			t.Fatalf("stream %d length %d out of range", i, length)
		}
		if err := brs[i].init(remain[start : start+length]); err != nil {
			t.Fatalf("br[%d].init: %v", i, err)
		}
		start += length
	}
	if err := brs[3].init(remain[start:]); err != nil {
		t.Fatalf("br[3].init: %v", err)
	}
	limit := dstEvery - fast8bSymbols - 2
	if limit <= 0 {
		t.Fatalf("plainSize %d gives non-positive asm limit %d", plainSize, limit)
	}
	for i := range brs {
		if !brs[i].canUseAsm() {
			t.Fatalf("br[%d] cannot use asm (off=%d)", i, brs[i].off)
		}
		brs[i].prepareForAsm()
	}
	ctx := &decompress4xContext{
		pbr:      &brs,
		peekBits: uint8((64 - int(tableLog)) & 63),
		out:      &out[0],
		dstEvery: dstEvery,
		tbl:      &tbl[0],
		limit:    &out[limit],
		ilowest:  &remain[0],
	}
	for i := range brs {
		ctx.ip[i] = &brs[i].in[brs[i].off]
	}
	return ctx, &brs, out, tbl
}

func checkContextLayout(t *testing.T) {
	t.Helper()
	if unsafe.Sizeof(decompress4xContext{}) != 104 {
		t.Fatalf("sizeof decompress4xContext = %d, want 104", unsafe.Sizeof(decompress4xContext{}))
	}
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"pbr", unsafe.Offsetof(decompress4xContext{}.pbr), 0},
		{"peekBits", unsafe.Offsetof(decompress4xContext{}.peekBits), 8},
		{"out", unsafe.Offsetof(decompress4xContext{}.out), 16},
		{"dstEvery", unsafe.Offsetof(decompress4xContext{}.dstEvery), 24},
		{"tbl", unsafe.Offsetof(decompress4xContext{}.tbl), 32},
		{"decoded", unsafe.Offsetof(decompress4xContext{}.decoded), 40},
		{"limit", unsafe.Offsetof(decompress4xContext{}.limit), 48},
		{"ilowest", unsafe.Offsetof(decompress4xContext{}.ilowest), 56},
		{"ip", unsafe.Offsetof(decompress4xContext{}.ip), 64},
		{"inner", unsafe.Offsetof(decompress4xContext{}.inner), 96},
		{"bitReaderShifted.off", unsafe.Offsetof(bitReaderShifted{}.off), 24},
		{"bitReaderShifted.value", unsafe.Offsetof(bitReaderShifted{}.value), 32},
		{"bitReaderShifted.bitsRead", unsafe.Offsetof(bitReaderShifted{}.bitsRead), 40},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Fatalf("offsetof %s = %d, want %d", c.name, c.got, c.want)
		}
	}
	if unsafe.Sizeof(bitReaderShifted{}) != 48 {
		t.Fatalf("sizeof bitReaderShifted = %d, want 48", unsafe.Sizeof(bitReaderShifted{}))
	}
}

func kernelSuite(t *testing.T, tag string, fn func(*decompress4xContext)) {
	t.Helper()
	checkContextLayout(t)
	samples := []struct {
		name string
		tl   uint8
		size int
	}{
		{"u64_4096", 6, 4096},
		{"u128_8192", 7, 8192},
	}
	for _, s := range samples {
		comp, plain := loadSample(t, s.name)
		ctx, brs, out, tbl := buildCtx(t, comp, s.size, s.tl)
		fn(ctx)
		decoded := ctx.decoded
		if decoded <= 0 {
			t.Fatalf("%s/%s: kernel decoded %d bytes (did not enter inner loop)", tag, s.name, decoded)
		}
		if decoded%28 != 0 {
			t.Fatalf("%s/%s: decoded=%d not a multiple of 4*7", tag, s.name, decoded)
		}
		per := decoded / 4
		if per > ctx.dstEvery || per > len(plain) {
			t.Fatalf("%s/%s: perStream=%d exceeds dstEvery=%d", tag, s.name, per, ctx.dstEvery)
		}
		// Verify the bytes written by the kernel, per stream, against the
		// original plaintext that produced the compressed stream.
		for i := 0; i < 4; i++ {
			got := out[i*ctx.dstEvery : i*ctx.dstEvery+per]
			want := plain[i*ctx.dstEvery : i*ctx.dstEvery+per]
			if !bytes.Equal(got, want) {
				for j := range got {
					if got[j] != want[j] {
						t.Fatalf("%s/%s: stream %d byte %d = %#x want %#x", tag, s.name, i, j, got[j], want[j])
					}
				}
			}
		}
		// Restore asm reader state and decode the remaining bytes exactly as
		// upstream Decompress4X does, then compare the complete plaintext.
		for i := range brs {
			if err := brs[i].restoreFromAsm(); err != nil {
				t.Fatalf("%s/%s: br[%d].restoreFromAsm: %v", tag, s.name, i, err)
			}
		}
		remainBytes := ctx.dstEvery - per
		outAdv := out[per:]
		tl := s.tl
		tlMask := uint16(1<<tl - 1)
		for i := 0; i < 4; i++ {
			offset := ctx.dstEvery * i
			endsAt := offset + remainBytes
			if endsAt > len(outAdv) {
				endsAt = len(outAdv)
			}
			br := &brs[i]
			bitsLeft := br.remaining()
			for bitsLeft > 0 {
				br.fill()
				if offset >= endsAt {
					t.Fatalf("%s/%s: stream %d overrun", tag, s.name, i)
				}
				val := br.peekBitsFast(tl)
				v := tbl[int(val)&int(tlMask)].entry
				nBits := uint8(v)
				br.advance(nBits)
				bitsLeft -= uint(nBits)
				outAdv[offset] = uint8(v >> 8)
				offset++
			}
			if offset != endsAt {
				t.Fatalf("%s/%s: stream %d short output %d != %d", tag, s.name, i, offset, endsAt)
			}
			if err := br.close(); err != nil {
				t.Fatalf("%s/%s: br[%d].close: %v", tag, s.name, i, err)
			}
		}
		if !bytes.Equal(out, plain) {
			for j := range out {
				if out[j] != plain[j] {
					t.Fatalf("%s/%s: full output differs at %d: %#x want %#x", tag, s.name, j, out[j], plain[j])
				}
			}
		}
	}

	// Boundary: output limit at out start => zero kernel iterations, output
	// must stay untouched and reader state must round-trip via restoreFromAsm.
	comp, plain := loadSample(t, "u64_4096")
	ctx, brs, out, _ := buildCtx(t, comp, 4096, 6)
	for i := range out {
		out[i] = 0xee
	}
	ctx.limit = ctx.out
	fn(ctx)
	if ctx.decoded != 0 {
		t.Fatalf("%s limit-boundary: decoded=%d, want 0", tag, ctx.decoded)
	}
	for i, v := range out {
		if v != 0xee {
			t.Fatalf("%s limit-boundary: output modified at %d", tag, i)
		}
	}
	_ = plain
	for i := range brs {
		if err := brs[i].restoreFromAsm(); err != nil {
			t.Fatalf("%s limit-boundary: restore br[%d]: %v", tag, i, err)
		}
	}

	// Boundary: input bound at stream 0's window => zero iterations.
	ctx, brs, out, _ = buildCtx(t, comp, 4096, 6)
	for i := range out {
		out[i] = 0xee
	}
	ctx.ilowest = ctx.ip[0]
	fn(ctx)
	if ctx.decoded != 0 {
		t.Fatalf("%s input-boundary: decoded=%d, want 0", tag, ctx.decoded)
	}
	for i, v := range out {
		if v != 0xee {
			t.Fatalf("%s input-boundary: output modified at %d", tag, i)
		}
	}
	for i := range brs {
		if err := brs[i].restoreFromAsm(); err != nil {
			t.Fatalf("%s input-boundary: restore br[%d]: %v", tag, i, err)
		}
	}
}

var sinkD4x byte

func benchKernel(b *testing.B, fn func(*decompress4xContext)) {
	comp, _ := loadSample(b, "u128_8192")
	tmplCtx, _, out, _ := buildCtx(b, comp, 8192, 7)
	tmplBrs := *tmplCtx.pbr
	var brs [4]bitReaderShifted
	ctx := *tmplCtx
	ctx.pbr = &brs
	brs = tmplBrs
	b.SetBytes(8192)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		brs = tmplBrs
		ctx = *tmplCtx
		ctx.pbr = &brs
		b.StartTimer()
		fn(&ctx)
	}
	b.StopTimer()
	sinkD4x = out[0]
}
