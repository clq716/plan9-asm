//go:build arm64 || plan9_record

// Origin: the plain Go code from klauspost/compress, zstd/seqdec_generic.go (BSD-3-Clause).

// Copyright 2019+ Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style license; see the LICENSE
// file of github.com/klauspost/compress.

package zstd

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(*sequenceDecs, *bitReader, *decodeAsmContext) int

// portOther is the arm64 version of klauspost/compress, for the benchmark.
var portOther portFn

// refBits and refDecode follow seqdec_generic.go of klauspost/compress/zstd, with
// the error codes and the write-back rules of the assembly.
type refBits struct {
	value    uint64
	cursor   int
	bitsRead uint8
}

func (s refBits) get(n uint8) (refBits, int) {
	if n == 0 {
		return s, 0
	}
	v := uint32((s.value << (s.bitsRead & 63)) >> ((64 - n) & 63))
	s.bitsRead += n
	return s, int(v)
}

func (s refBits) fill(in []byte) refBits {
	if s.bitsRead < 32 {
		return s
	}
	if s.cursor >= 4 {
		s.cursor -= 4
		s.value = (s.value << 32) | uint64(binary.LittleEndian.Uint32(in[s.cursor:]))
		s.bitsRead -= 32
		return s
	}
	s.bitsRead -= uint8(8 * s.cursor)
	for s.cursor > 0 {
		s.cursor--
		s.value = (s.value << 8) | uint64(in[s.cursor])
	}
	return s
}

// refRejected is returned instead of an error code when bits are missing: the
// assembly then goes on with garbage and either finds an error later, usually 6
// before the next sequence, or returns 0 with bitsRead > 64.
const refRejected = -1

func refDecode(s *sequenceDecs, br *bitReader, ctx *decodeAsmContext) int {
	in, bs := br.in, refBits{br.value, br.cursor, br.bitsRead}
	prev0, prev1, prev2 := s.prevOffset[0], s.prevOffset[1], s.prevOffset[2]
	llTable, mlTable, ofTable := ctx.llTable, ctx.mlTable, ctx.ofTable
	llState, mlState, ofState := decSymbol(ctx.llState), decSymbol(ctx.mlState), decSymbol(ctx.ofState)
	litRemain, seqSize := ctx.litRemain, s.seqSize
	seqs := ctx.seqs[:ctx.iteration+1]
	code, i, first := 0, 0, 0
	for i = range seqs {
		var v int
		bs = bs.fill(in)
		start := 8*bs.cursor + 64 - int(bs.bitsRead)
		moB := uint8(ofState >> 8)
		bs, v = bs.get(moB)
		mo := int(ofState>>32) + v
		bs = bs.fill(in)
		bs, v = bs.get(uint8(mlState >> 8))
		ml := int(mlState>>32) + v
		if i == len(seqs)-1 {
			first = start
		}
		bs = bs.fill(in)
		bs, v = bs.get(uint8(llState >> 8))
		ll := int(llState>>32) + v
		if bs.bitsRead > 64 {
			code = refRejected
			break
		}
		if moB > 1 {
			prev2, prev1, prev0 = prev1, prev0, mo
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
				if temp == 0 {
					temp = 1
				}
				if mo != 1 {
					prev2 = prev1
				}
				prev1 = prev0
				prev0 = temp
				mo = temp
			}
		}
		seqs[i] = seqVals{ll, ml, mo}
		seqSize += ll + ml
		litRemain -= ll
		if litRemain < 0 {
			code = 4
			break
		}
		if ml > 0x20002 {
			code = 2
			break
		}
		if mo == 0 && ml > 0 {
			code = 1
			break
		}
		if i == len(seqs)-1 {
			break
		}
		bs = bs.fill(in)
		bs, v = bs.get(uint8(llState))
		llState = llTable[int(uint16(llState>>16))+v]
		bs, v = bs.get(uint8(mlState))
		mlState = mlTable[int(uint16(mlState>>16))+v]
		bs, v = bs.get(uint8(ofState))
		ofState = ofTable[int(uint16(ofState>>16))+v]
	}
	ctx.iteration = len(seqs) - 1 - i
	ctx.litRemain, s.seqSize = litRemain, seqSize
	if code != 0 {
		return code
	}
	ctx.iteration = -1
	s.prevOffset = [3]int{prev0, prev1, prev2}
	// The assembly refills to the last byte boundary before each sequence.
	left := 8*bs.cursor + 64 - int(bs.bitsRead)
	br.cursor = max((first+7)/8-8, 0)
	br.bitsRead = uint8(8*br.cursor + 64 - left)
	if len(in) >= 8 {
		br.value = binary.LittleEndian.Uint64(in[br.cursor:])
	} else {
		br.value = bs.value
	}
	return 0
}

// refCode is one length or offset code: value = base + extra bits.
type refCode struct {
	base uint32
	bits uint8
}

// refCodes returns the literal length, match length and offset codes of RFC 8878.
func refCodes() (ll, ml, of []refCode) {
	grow := func(c []refCode, base uint32, bits ...uint8) []refCode {
		for _, b := range bits {
			c = append(c, refCode{base, b})
			base += 1 << b
		}
		return c
	}
	ll = grow(nil, 0, make([]uint8, 16)...)
	ll = grow(ll, 16, 1, 1, 1, 1, 2, 2, 3, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	ml = grow(nil, 3, make([]uint8, 32)...)
	ml = grow(ml, 35, 1, 1, 1, 1, 2, 2, 3, 3, 4, 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	of = []refCode{{0, 0}, {1, 1}}
	for b := uint8(2); b <= 30; b++ {
		of = append(of, refCode{1<<b - 3, b})
	}
	return
}

// refTable builds a valid FSE decoding table with 1<<log entries.
func refTable(dst []decSymbol, log int, pick func() refCode) {
	count, codes := map[refCode]int{}, make([]refCode, 1<<log)
	for i := range codes {
		codes[i] = pick()
		count[codes[i]]++
	}
	for i, c := range codes {
		x := count[c]
		count[c]++
		nb := log - (bits.Len(uint(x)) - 1)
		next := x<<nb - 1<<log
		dst[i] = decSymbol(c.base)<<32 | decSymbol(next)<<16 | decSymbol(c.bits)<<8 | decSymbol(nb)
	}
}

// portTables is a set of tables; kind selects the distribution. The extra bits and
// the logs add up to at most 56, for kind 2 to exactly 56.
type portTables struct{ ll, ml, of []decSymbol }

func newPortTables(rng *rand.Rand, kind int, alloc func(n int) []decSymbol) (t portTables) {
	ll, ml, of := refCodes()
	small := func(c []refCode, k int) func() refCode { // small codes are frequent
		return func() refCode { return c[min(rng.IntN(len(c)), rng.IntN(len(c)), rng.IntN(k))] }
	}
	any := func(c []refCode) func() refCode { return func() refCode { return c[rng.IntN(len(c))] } }
	atMost := func(c []refCode, bits int) []refCode {
		n := len(c)
		for int(c[n-1].bits) > bits {
			n--
		}
		return c[:n]
	}
	logs := [3]int{5 + rng.IntN(5), 5 + rng.IntN(5), 5 + rng.IntN(4)}
	bo := 14 + rng.IntN(12)
	bl := rng.IntN(56 - logs[0] - logs[1] - logs[2] - bo + 1)
	bm := 56 - logs[0] - logs[1] - logs[2] - bo - bl
	pl, pm, po := small(atMost(ll, bl), len(ll)), small(atMost(ml, bm), len(ml)), any(of[:bo+1])
	switch kind {
	case 1: // repeat offsets, half of them without literals
		pl, po = small(ll, 3), small(of, 4)
	case 2: // 56 bits are frequent: all codes differ, so the states need 9, 9 and 8 bits
		logs = [3]int{9, 9, 8}
		other := func(bits int) func() refCode {
			return func() refCode { return refCode{3 + rng.Uint32N(5000), uint8(bits)} }
		}
		bo = 2 + rng.IntN(27)
		bl = rng.IntN(min(16, 30-bo) + 1)
		if 30-bo-bl > 16 {
			bl = 14 - bo + rng.IntN(3)
		}
		pl, pm, po = other(bl), other(30-bo-bl), other(bo)
	case 3: // RLE tables, often without any bits
		logs = [3]int{}
		pl, pm, po = small(ll, 20), small(ml, 40), small(of, 5)
	case 4: // matches that are empty or too long, new offsets of 0
		pm = any(append([]refCode{{0x1fffe, 3}, {0, 0}, {0, 0}, {0, 1}}, ml[:12]...))
		pl, po = small(ll, 4), any(append([]refCode{{0, 2}}, of[:4]...))
	}
	t.ll, t.ml, t.of = alloc(1<<logs[0]), alloc(1<<logs[1]), alloc(1<<logs[2])
	refTable(t.ll, logs[0], pl)
	refTable(t.ml, logs[1], pm)
	refTable(t.of, logs[2], po)
	return t
}

// portReader returns a reader with left unread bits; extra bytes of the window
// have been consumed but not refilled, as after bitReader.fill.
func portReader(in []byte, left, extra int) *bitReader {
	b := golden.New[bitReader](extra)
	*b = bitReader{in: in}
	if len(in) >= 8 {
		b.cursor = min(max((left+7)/8-8, 0)+extra, len(in)-8)
		b.value = binary.LittleEndian.Uint64(in[b.cursor:])
	} else {
		for i := len(in) - 1; i >= 0; i-- {
			b.value = b.value<<8 | uint64(in[i])
		}
	}
	b.bitsRead = uint8(8*b.cursor + 64 - left)
	return b
}

// dropLow removes the lowest n bits of the little endian integer in.
func dropLow(in []byte, n int) []byte {
	out := make([]byte, len(in)-n/8)
	for i := range out {
		v := uint(in[i+n/8])
		if i+n/8+1 < len(in) {
			v |= uint(in[i+n/8+1]) << 8
		}
		out[i] = byte(v >> (n % 8))
	}
	return out
}

func TestPort(t *testing.T) {
	rec, recBMI2 := golden.Open(t, "port"), golden.Open(t, "overread_bmi2")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		codes := map[int]int{}
		rng := golden.NewRand(1)
		for _, size := range golden.Lens(40, 64, 100, 300) {
			for kind := 0; kind < 5 && size > 0; kind++ {
				for round := 0; round < 2; round++ {
					tab := newPortTables(rng, kind, func(n int) []decSymbol { return golden.Buf[decSymbol](n) })
					for k := 0; k < 6; k++ {
						code := portCase(t, im, rec, recBMI2, rng, tab, size, kind, k)
						codes[code]++
					}
				}
			}
		}
		for _, c := range []int{0, 1, 2, 4, refRejected} {
			if codes[c] < 20 {
				t.Errorf("result %d was tested only %d times", c, codes[c])
			}
		}
	})
}

func portCase(t *testing.T, im golden.Impl[portFn], rec, recBMI2 *golden.Recorder, rng *rand.Rand, tab portTables, size, kind, k int) int {
	stream := make([]byte, size)
	golden.Fill(rng, stream)
	left := 8*size - 1 - rng.IntN(min(8*size, 34))
	if k == 1 {
		left = 8*size - 1 // only the end mark has been read
	}
	ctx0 := decodeAsmContext{
		llTable: tab.ll, mlTable: tab.ml, ofTable: tab.of,
		llState:   uint64(tab.ll[rng.IntN(len(tab.ll))]),
		mlState:   uint64(tab.ml[rng.IntN(len(tab.ml))]),
		ofState:   uint64(tab.of[rng.IntN(len(tab.of))]),
		litRemain: 1 << 40,
	}
	prev := [3]int{rng.IntN(1 << 20), rng.IntN(1 << 20), rng.IntN(1 << 20)}
	if kind == 1 || kind == 4 {
		prev = [3]int{rng.IntN(3), rng.IntN(3), rng.IntN(3)}
	}
	seqSize0 := rng.IntN(1000)

	// How many sequences does the stream hold?
	run := func(n int) (int, []seqVals, decodeAsmContext, bitReader) {
		s, br, ctx := &sequenceDecs{prevOffset: prev}, portReader(stream, left, 0), ctx0
		ctx.seqs, ctx.iteration = make([]seqVals, n), n-1
		code := refDecode(s, br, &ctx)
		return code, ctx.seqs, ctx, *br
	}
	n, limit := 1, 20+size/2
	code, all, ctx, _ := run(limit)
	full := limit - 1 - ctx.iteration
	switch {
	case k == 0 && full > 0, k == 1 && full > 0: // the whole stream
		n = full
	case k == 2: // one or two sequences too many
		n = min(full+1+rng.IntN(2), limit)
	case code == refRejected || code == 0:
		n = 1 + rng.IntN(max(full, 1))
	default: // include the bad sequence
		n = min(full+1+rng.IntN(3), limit)
	}
	if k == 0 {
		if code, _, _, br := run(n); code == 0 {
			rest := 8*br.cursor + 64 - int(br.bitsRead)
			stream = dropLow(stream, rest) // no bits remain
			left -= rest
			if len(stream) == 0 {
				stream = []byte{1}
			}
		}
	}
	lit := 0
	for _, q := range all[:n] {
		lit += q.ll
	}
	ctx0.litRemain = lit + (k&1)*rng.IntN(100)
	if k == 3 && kind != 4 { // not enough literals
		ctx0.litRemain = -1
		for _, q := range all[:1+rng.IntN(n)] {
			ctx0.litRemain += q.ll
		}
	}
	ctx0.iteration = n - 1

	in := golden.Place[byte](k, len(stream))
	copy(in, stream)
	s := &sequenceDecs{prevOffset: prev, seqSize: seqSize0}
	br := portReader(in, left, rng.IntN(4))
	br0 := *br
	c := ctx0
	c.seqs = golden.Place[seqVals](k, n)

	wantS, wantBR, wantC := *s, *br, c
	wantC.seqs = slices.Clone(c.seqs)
	want := refDecode(&wantS, &wantBR, &wantC)

	group := fmt.Sprint("n", size)
	inputs := []any{in, tab.ll, tab.ml, tab.of, c.llState, c.mlState, c.ofState, c.iteration, c.litRemain, s.prevOffset, s.seqSize, br.value, br.cursor, br.bitsRead}
	// After an overread the two amd64 versions leave different garbage in the
	// sequence that is cut short, so that is recorded for BMI2 only.
	var cut, whole *golden.Case
	if want != refRejected {
		cut = rec.Case(im.Name, group, inputs...)
	}
	if want == refRejected && im.Name != "amd64" {
		whole = recBMI2.Case(im.Name, group, inputs...)
	}
	got := im.Fn(s, br, &c)
	where := fmt.Sprintf("%s size=%d kind=%d k=%d n=%d left=%d", im.Name, size, kind, k, n, left)
	if br.in == nil || &br.in[0] != &in[0] {
		t.Fatalf("%s: br.in was changed", where)
	}
	out := func(seqs []seqVals) []any {
		return []any{got, seqs, c.iteration, c.litRemain, s.seqSize, s.prevOffset, br.value, br.cursor, br.bitsRead}
	}
	seqs := c.seqs
	if want == refRejected {
		if got == 0 && br.bitsRead <= 64 {
			t.Fatalf("%s: overread not reported", where)
		}
		if d := golden.Diff(c.seqs[:n-1-wantC.iteration], wantC.seqs[:n-1-wantC.iteration]); d != "" {
			t.Fatalf("%s: %s", where, d)
		}
	} else {
		if d := golden.Diff(seqs, wantC.seqs); d != "" {
			t.Fatalf("%s: %s", where, d)
		}
		if got != want || c.iteration != wantC.iteration || c.litRemain != wantC.litRemain || s.seqSize != wantS.seqSize || s.prevOffset != wantS.prevOffset {
			t.Fatalf("%s: got %d %d %d %d %v\nwant %d %d %d %d %v", where, got, c.iteration, c.litRemain, s.seqSize, s.prevOffset,
				want, wantC.iteration, wantC.litRemain, wantS.seqSize, wantS.prevOffset)
		}
		if br.value != wantBR.value || br.cursor != wantBR.cursor || br.bitsRead != wantBR.bitsRead {
			t.Fatalf("%s: reader %x %d %d, want %x %d %d, was %x %d %d", where, br.value, br.cursor, br.bitsRead,
				wantBR.value, wantBR.cursor, wantBR.bitsRead, br0.value, br0.cursor, br0.bitsRead)
		}
	}
	if cut != nil {
		cut.Out(out(seqs)...)
	}
	if whole != nil {
		whole.Out(out(c.seqs)...)
	}
	return want
}

// portBench calls decode repeatedly on one block.
func portBench(b *testing.B, label string, s0 sequenceDecs, br0 bitReader, ctx0 decodeAsmContext) {
	run := func(fn portFn, N int) {
		s, br, ctx := s0, br0, ctx0
		for i := 0; i < N; i++ {
			s.prevOffset = s0.prevOffset
			br = br0
			ctx.iteration, ctx.litRemain = ctx0.iteration, ctx0.litRemain
			if code := fn(&s, &br, &ctx); code != 0 {
				b.Fatal("error code ", code)
			}
		}
	}
	golden.Bench(b, impls, label, len(br0.in), run)
	golden.Ref(b, "go", label, len(br0.in), func(N int) { run(refDecode, N) })
	if portOther != nil {
		golden.Ref(b, "asm:klauspost", label, len(br0.in), func(N int) { run(portOther, N) })
	}
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(1)
	make1 := func(n int) []decSymbol { return make([]decSymbol, n) }
	typical, wide := newPortTables(rng, 0, make1), newPortTables(rng, 2, make1)
	for _, x := range []struct {
		label string
		n     int
		tab   portTables
	}{{"n=1", 1, typical}, {"n=4", 4, typical}, {"n=32", 32, typical}, {"n=256", 256, typical}, {"longest_codes_n=256", 256, wide}} {
		in := make([]byte, 16*x.n)
		golden.Fill(rng, in)
		s := sequenceDecs{prevOffset: [3]int{1, 4, 8}}
		ctx := decodeAsmContext{
			llTable: x.tab.ll, mlTable: x.tab.ml, ofTable: x.tab.of,
			llState: uint64(x.tab.ll[1]), mlState: uint64(x.tab.ml[2]), ofState: uint64(x.tab.of[3]),
			iteration: x.n - 1, seqs: make([]seqVals, x.n), litRemain: 1 << 40,
		}
		portBench(b, x.label, s, *portReader(in, 8*len(in)-1, 0), ctx)
	}
	s, br, ctx := portFixture()
	portBench(b, "real_n=1525", s, br, ctx)
}
