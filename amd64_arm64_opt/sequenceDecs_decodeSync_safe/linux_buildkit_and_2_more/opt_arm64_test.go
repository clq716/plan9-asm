// Origin: refSync follows the plain Go code from klauspost/compress, zstd/seqdec_generic.go (BSD-3-Clause).

// Copyright 2019+ Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style license; see the LICENSE
// file of github.com/klauspost/compress.

package zstd

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/sequenceDecs_decodeSync_safe/linux_buildkit_and_2_more/upstream"

	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(*sequenceDecs, *bitReader, *decodeSyncAsmContext) int

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialSequenceDecs_decodeSync_safe_arm64)},
	{Name: "opt", Need: "sve", Fn: sequenceDecs_decodeSync_safe_arm64},
}

const (
	// This version turns a previous offset of 0 into 1.
	zeroBecomesOne = true
	// The caller guarantees that a sequence has at most 56 bits, and the reader is
	// refilled once per sequence instead of twice.
	oneRefill = false
	// The safe version does not touch anything after the output and the literals. The
	// other one needs this room there, and reports missing space if the output has less.
	safe  = true
	slack = 0
)

type seqVals struct{ ll, ml, mo int }

// refRejected is returned instead of an error code when bits are missing within a
// sequence: the assembly then goes on with garbage and either finds an error later
// or returns 0 with bitsRead > 64.
const refRejected = -1

// refSync has the error codes and the write-back rules of the assembly. If seqs is not nil
// it only collects the sequences. It returns the code and the position reached in the output.
func refSync(s *sequenceDecs, br *bitReader, ctx *decodeSyncAsmContext, seqs *[]seqVals) (int, int) {
	in, bs := br.in, refBits{br.value, br.cursor, br.bitsRead}
	prev := &s.prevOffset
	llState, mlState, ofState := decSymbol(ctx.llState), decSymbol(ctx.mlState), decSymbol(ctx.ofState)
	lit, t, mid, last := 0, ctx.outPosition, 0, ctx.iteration
	out := ctx.out[:cap(ctx.out)]
	for i := 0; i <= last; i++ {
		var v int
		bs = bs.fill(in)
		if bs.bitsRead > 64 {
			return 6, t
		}
		if oneRefill && i == last {
			mid = 8*bs.cursor + 64 - int(bs.bitsRead)
		}
		moB := uint8(ofState >> 8)
		bs, v = bs.get(moB)
		mo := int(ofState>>32) + v
		bs = bs.fill(in)
		bs, v = bs.get(uint8(mlState >> 8))
		ml := int(mlState>>32) + v
		if bs.bitsRead > 64 {
			if oneRefill {
				return refRejected, t
			}
			return 6, t
		}
		if !oneRefill && i == last {
			mid = 8*bs.cursor + 64 - int(bs.bitsRead)
		}
		bs = bs.fill(in)
		bs, v = bs.get(uint8(llState >> 8))
		ll := int(llState>>32) + v
		if bs.bitsRead > 64 {
			return refRejected, t
		}
		if moB > 1 {
			*prev = [3]int{mo, prev[0], prev[1]}
		} else {
			if ll == 0 {
				mo++
			}
			if mo == 0 {
				mo = prev[0]
			} else {
				index := mo
				if mo == 3 {
					mo = prev[0] - 1
				} else {
					mo = prev[mo]
				}
				if mo == 0 && zeroBecomesOne {
					mo = 1
				}
				if index != 1 {
					prev[2] = prev[1]
				}
				prev[1], prev[0] = prev[0], mo
			}
		}
		ctx.litRemain -= ll
		if ctx.litRemain < 0 {
			ctx.ll = ll
			return 4, t
		}
		if ml > 0x20002 {
			ctx.ml = ml
			return 2, t
		}
		if mo == 0 && ml > 0 {
			ctx.ml = ml
			return 1, t
		}
		if seqs != nil {
			*seqs = append(*seqs, seqVals{ll, ml, mo})
		} else {
			if t+ll+ml+slack > len(out) {
				ctx.ll, ctx.ml, ctx.outPosition = ll, ml, t
				return 5, t
			}
			copy(out[t:t+ll], ctx.literals[lit:])
			t += ll
			lit += ll
			if mo > t+len(ctx.history) || mo > ctx.windowSize {
				ctx.mo, ctx.outPosition = mo, t
				return 3, t
			}
			for range ml {
				if v := mo - t; v > 0 {
					out[t] = ctx.history[len(ctx.history)-v]
				} else {
					out[t] = out[t-mo]
				}
				t++
			}
		}
		if i == last {
			break
		}
		bs = bs.fill(in)
		bs, v = bs.get(uint8(llState))
		llState = ctx.llTable[int(uint16(llState>>16))+v]
		bs, v = bs.get(uint8(mlState))
		mlState = ctx.mlTable[int(uint16(mlState>>16))+v]
		bs, v = bs.get(uint8(ofState))
		ofState = ctx.ofTable[int(uint16(ofState>>16))+v]
	}
	s.seqSize += t - ctx.outPosition
	ctx.outPosition, ctx.litPosition = t, lit
	// The assembly refills to the last byte boundary.
	left := 8*bs.cursor + 64 - int(bs.bitsRead)
	br.cursor = max((mid+7)/8-8, 0)
	br.bitsRead = uint8(8*br.cursor + 64 - left)
	if len(in) >= 8 {
		br.value = binary.LittleEndian.Uint64(in[br.cursor:])
	} else {
		br.value = bs.value
	}
	return 0, t
}

// newTables returns random valid tables; kind selects the distribution.
func newTables(rng *rand.Rand, kind int) (t tables) {
	ll, ml, of := refCodes()
	small := func(c []refCode, k int) func(int) refCode { // small codes are frequent
		return func(int) refCode { return c[min(rng.IntN(len(c)), rng.IntN(len(c)), rng.IntN(k))] }
	}
	any := func(c []refCode) func(int) refCode { return func(int) refCode { return c[rng.IntN(len(c))] } }
	mix := func(low, high []refCode, percent int) func(int) refCode {
		return func(int) refCode {
			if rng.IntN(100) < percent {
				return high[rng.IntN(len(high))]
			}
			return low[rng.IntN(len(low))]
		}
	}
	logs := [3]int{5 + rng.IntN(5), 5 + rng.IntN(5), 5 + rng.IntN(4)}
	pl, pm, po := small(ll[:27], 27), small(ml[:44], 44), any(of[:11])
	switch kind {
	case 1: // repeat offsets, half of them without literals
		pl, po = small(ll, 3), small(of, 4)
	case 2: // around 56 bits per sequence: all codes differ, so the states need 9, 9 and 8 bits
		logs = [3]int{9, 9, 8}
		other := func(base uint32, bits, spread uint8) func(int) refCode {
			return func(int) refCode { return refCode{base + rng.Uint32N(400), bits + uint8(rng.IntN(int(spread)))} }
		}
		if oneRefill {
			pl, pm, po = other(0, 8, 2), other(3, 8, 2), other(3, 10, 3)
		} else {
			pl, pm, po = other(0, 8, 3), other(3, 9, 3), other(3, 11, 3)
		}
	case 3: // RLE tables, often without any bits
		logs = [3]int{}
		pl, pm, po = small(ll, 24), small(ml, 40), small(of, 9)
	case 4: // matches that are too long, new offsets of 0
		pm = any(append([]refCode{{0x1fffe, 3}}, ml[:12]...))
		pl, po = small(ll, 4), any(append([]refCode{{0, 2}}, of[:4]...))
	case 5: // short lengths as in most files, now and then something else
		pl, pm, po = mix(ll[:8], ll[8:26], 6), mix(ml[:24], ml[24:43], 8), mix(of[4:12], of[:4], 10)
	case 6: // Now and then a sequence with more than 56 bits: the codes with many extra bits
		// all differ, so the states need 9, 9 and 8 bits.
		logs = [3]int{9, 9, 8}
		wide := func(low []refCode, base uint32, bits, percent int) func(int) refCode {
			return func(int) refCode {
				if rng.IntN(100) < percent {
					return refCode{base + rng.Uint32N(400), uint8(bits + rng.IntN(3))}
				}
				return low[rng.IntN(len(low))]
			}
		}
		high := 15 + rng.IntN(35)
		pl, pm, po = wide(ll[:8], 0, 9, high), wide(ml[:24], 3, 9, high), wide(of[4:9], 3, 14, high)
	case 7: // nothing but matches of 34 to 58 bytes
		pl, pm, po = any(ll[:8]), any(ml[31:39]), any(of[5:9])
	}
	t.ll, t.ml, t.of = check.Buf[decSymbol](1<<logs[0]), check.Buf[decSymbol](1<<logs[1]), check.Buf[decSymbol](1<<logs[2])
	refTable(t.ll, logs[0], pl)
	refTable(t.ml, logs[1], pm)
	refTable(t.of, logs[2], po)
	return t
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		codes := map[int]int{}
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, size := range check.Lens(36, 64, 100, 200) {
			for kind := 0; kind < 5 && size > 0; kind++ {
				tab := newTables(rng, kind)
				for k := 0; k < 8; k++ {
					codes[oneCase(t, im, rec, rng, tab, size, kind, k)]++
				}
			}
		}
		for i := range 160 { // long enough for the groups of sequences
			kind := []int{5, 5, 5, 6, 1, 0, 5, 3}[i/8%8]
			if kind == 6 && oneRefill {
				kind = 5
			}
			codes[oneCase(t, im, rec, rng, newTables(rng, kind), 150+rng.IntN(450), kind, i%8)]++
		}
		for i := range 48 {
			codes[oneCase(t, im, rec, rng, newTables(rng, 7), 30+rng.IntN(170), 7, i%8)]++
		}
		for _, c := range []int{0, 1, 2, 3, 4, 5, 6, refRejected} {
			if codes[c] < 5 && !check.Varied() { // other random inputs may reach a rare result less often
				t.Errorf("result %d was tested only %d times", c, codes[c])
			}
		}
	})
}

// oneCase decodes a random stream.
func oneCase(t *testing.T, im check.Impl[optFn], rec *check.Recorder, rng *rand.Rand, tab tables, size, kind, k int) int {
	stream := randomStream(rng, size)
	left := 8*size - 1 - rng.IntN(min(8*size, 34))
	if k == 1 {
		left = 8*size - 1 // only the end mark has been read
	}
	ctx0 := decodeSyncAsmContext{
		llTable: tab.ll, mlTable: tab.ml, ofTable: tab.of,
		llState:     uint64(tab.ll[rng.IntN(len(tab.ll))]),
		mlState:     uint64(tab.ml[rng.IntN(len(tab.ml))]),
		ofState:     uint64(tab.of[rng.IntN(len(tab.of))]),
		litRemain:   1 << 40,
		litPosition: 77, ll: -1, ml: -2, mo: -3,
	}
	prev := [3]int{1 + rng.IntN(300), 1 + rng.IntN(300), 1 + rng.IntN(50)}
	if kind == 1 || kind == 4 {
		prev = [3]int{1 + rng.IntN(3), 1 + rng.IntN(3), 1 + rng.IntN(40)}
	}
	seqSize0 := rng.IntN(1000)

	// How many sequences does the stream hold?
	run := func(n int) (int, []seqVals, bitReader) {
		s, br, ctx, seqs := &sequenceDecs{prevOffset: prev}, newReader(stream, left, 0), ctx0, []seqVals{}
		ctx.iteration = n - 1
		code, _ := refSync(s, br, &ctx, &seqs)
		return code, seqs, *br
	}
	n, limit := 1, 20+size/2
	code, all, _ := run(limit)
	full := len(all)
	switch {
	case k == 0 && full > 0, k == 1 && full > 0, k >= 3 && full > 0 && rng.IntN(2) == 0: // the whole stream
		n = full
	case k == 2: // one or two sequences too many
		n = min(full+1+rng.IntN(2), limit)
	case code == 6 || code == refRejected || code == 0:
		n = 1 + rng.IntN(max(full, 1))
	default: // include the bad sequence
		n = min(full+1+rng.IntN(3), limit)
	}
	if k == 0 {
		if code, _, br := run(n); code == 0 {
			rest := 8*br.cursor + 64 - int(br.bitsRead)
			stream = dropLow(stream, rest) // no bits remain
			left -= rest
			if len(stream) == 0 {
				stream = []byte{1}
			}
		}
	}
	ctx0.iteration = n - 1

	// Give the sequences exactly what they need, or a little less.
	start := rng.IntN(2) * rng.IntN(70)
	if kind == 5 && rng.IntN(3) > 0 || kind == 7 && rng.IntN(2) > 0 {
		start = 4096 // no history is needed
	}
	lits, pos, hist, window := 0, start, 0, 1
	for _, q := range all[:min(n, full)] {
		lits += q.ll
		pos += q.ll
		hist, window = max(hist, q.mo-pos), max(window, q.mo)
		pos += q.ml
	}
	extra := (k & 1) * rng.IntN(100)
	ctx0.litRemain = lits + extra
	capacity := min(pos+extra, 40000)
	hist = min(hist, 20000)
	switch {
	case k == 3 && full > 0: // not enough literals
		ctx0.litRemain = rng.IntN(lits + 1)
	case k == 4: // offset too large
		if rng.IntN(2) == 0 {
			window = max(window-1-rng.IntN(20), 0)
		} else {
			hist = max(hist-1-rng.IntN(20), 0)
		}
	case k == 5: // not enough space
		capacity = max(capacity-1-rng.IntN(1+pos-start), start)
	case k == 6:
		window += 1 << 20
		hist += rng.IntN(100)
	}
	literals := check.Place[byte](k, ctx0.litRemain+min(slack, 16))
	check.Fill(rng, literals)
	ctx0.literals = literals[:ctx0.litRemain]
	ctx0.history = check.Place[byte](k/2, hist)
	check.Fill(rng, ctx0.history)
	whole := check.Place[byte](k, capacity+slack)
	check.Fill(rng, whole)
	ctx0.out = whole[:start]
	ctx0.outPosition, ctx0.windowSize = start, window

	in := check.Place[byte](k, len(stream))
	copy(in, stream)
	where := fmt.Sprintf("%s size=%d kind=%d k=%d n=%d left=%d", im.Name, size, kind, k, n, left)
	return call(t, im, rec, where, fmt.Sprint("n", size),
		sequenceDecs{prevOffset: prev, seqSize: seqSize0}, *newReader(in, left, rng.IntN(4)), ctx0, whole)
}

// call runs one implementation and the reference and compares everything they
// write. whole is the output with the room after it.
func call(t *testing.T, im check.Impl[optFn], rec *check.Recorder, where, group string, s0 sequenceDecs, br0 bitReader, c0 decodeSyncAsmContext, whole []byte) int {
	t.Helper()
	s, br, c := s0, br0, c0
	wantS, wantBR, wantC := s0, br0, c0
	wantWhole := slices.Clone(whole)
	wantC.out = wantWhole[:len(c.out):cap(c.out)]
	want, reached := refSync(&wantS, &wantBR, &wantC, nil)

	r := rec.Case(im.Name, group, br.in, c.llTable, c.mlTable, c.ofTable, c.llState, c.mlState, c.ofState, c.iteration, c.litRemain, c.literals, c.history,
		whole[:c.outPosition], cap(c.out), c.windowSize, s.prevOffset, s.seqSize, br.value, br.cursor, br.bitsRead)
	got := 0
	if len(where)%4 == 0 { // on a small stack, which has to grow
		done := make(chan bool)
		go func() { got = im.Fn(&s, &br, &c); done <- true }()
		<-done
	} else {
		got = im.Fn(&s, &br, &c)
	}

	// The original leaves garbage after the output, except for the safe version. The new
	// code does not, except after an error.
	seen := reached
	if want == 0 && (safe || im.Name == "opt") {
		seen = len(whole)
	}
	if d := check.Diff(whole[:seen], wantWhole[:seen]); d != "" {
		t.Fatalf("%s: code %d: %s", where, want, d)
	}
	if want == refRejected {
		if got == 0 && br.bitsRead <= 64 {
			t.Fatalf("%s: overread not reported", where)
		}
	} else {
		type result struct {
			code, iteration, litRemain, outPosition, litPosition, ll, ml, mo, seqSize int
			prev                                                                      [3]int
			value                                                                     uint64
			cursor                                                                    int
			bitsRead                                                                  uint8
		}
		a := result{got, c.iteration, c.litRemain, c.outPosition, c.litPosition, c.ll, c.ml, c.mo, s.seqSize, s.prevOffset, br.value, br.cursor, br.bitsRead}
		b := result{want, wantC.iteration, wantC.litRemain, wantC.outPosition, wantC.litPosition, wantC.ll, wantC.ml, wantC.mo, wantS.seqSize, wantS.prevOffset, wantBR.value, wantBR.cursor, wantBR.bitsRead}
		if a != b {
			t.Fatalf("%s:\n got %+v\nwant %+v", where, a, b)
		}
	}
	// After an overread the two versions must also agree with each other.
	r.Out(got, whole[:reached], c.iteration, c.litRemain, c.outPosition, c.litPosition, c.ll, c.ml, c.mo, s.seqSize, s.prevOffset, br.value, br.cursor, br.bitsRead)
	return want
}

// oneSeq returns a call with one sequence, given by RLE tables, or two of them.
func oneSeq(q seqVals, of refCode, n, start, hist, room int) (s sequenceDecs, br bitReader, c decodeSyncAsmContext, whole []byte) {
	entry := func(base int, bits uint8) []decSymbol {
		return []decSymbol{decSymbol(base)<<32 | decSymbol(bits)<<8}
	}
	s.prevOffset = [3]int{q.mo, 7, 9}
	c = decodeSyncAsmContext{
		llTable: entry(q.ll, 0), mlTable: entry(q.ml, 0), ofTable: entry(int(of.base), of.bits),
		iteration: n - 1, litRemain: n * q.ll, literals: check.Buf[byte](n*q.ll + min(slack, 16)), outPosition: start, windowSize: q.mo,
		history: check.Buf[byte](hist),
	}
	c.llState, c.mlState, c.ofState = uint64(c.llTable[0]), uint64(c.mlTable[0]), uint64(c.ofTable[0])
	whole = check.Buf[byte](room + slack)
	c.out = whole[:start]
	return s, *newReader(make([]byte, 9), 71, 0), c, whole
}

// TestOverlap covers all pairs of offset and match length up to two vectors, with the
// match in the output, in the history and across the border.
func TestOverlap(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(2)
		for mo := 1; mo <= 66; mo++ {
			for ml := 3; ml <= 66; ml += 1 + (mo+ml)%7 {
				start := [...]int{mo - 1, mo * 5 >> 3, 0}[rng.IntN(3)]
				n := 1 + (mo+ml)%2
				s, br, c, whole := oneSeq(seqVals{1, ml, mo}, refCode{0, 0}, n, start, max(mo-1-start, 0), start+n*(1+ml))
				check.Fill(rng, c.literals)
				check.Fill(rng, c.history)
				check.Fill(rng, whole[:start])
				where := fmt.Sprintf("%s mo=%d ml=%d start=%d", im.Name, mo, ml, start)
				if code := call(t, im, rec, where, fmt.Sprint("mo", mo), s, br, c, whole); code != 0 {
					t.Fatalf("%s: code %d", where, code)
				}
			}
		}
		// the longest match and a longer one; error 2 comes before 5
		for _, ml := range []int{0x20002, 0x20003} {
			for _, room := range []int{1 + ml, ml} {
				s, br, c, whole := oneSeq(seqVals{1, ml, 3}, refCode{0, 0}, 1, 0, 2, room)
				check.Fill(rng, c.literals)
				check.Fill(rng, c.history)
				want := 0
				if ml > 0x20002 {
					want = 2
				} else if room == ml {
					want = 5
				}
				if code := call(t, im, rec, fmt.Sprintf("%s ml=%#x", im.Name, ml), "longest", s, br, c, whole); code != want {
					t.Fatalf("%s ml=%#x: code %d, want %d", im.Name, ml, code, want)
				}
			}
		}
	})
}

// fixture returns a real block with a few thousand sequences.
func fixture(tb testing.TB) (sequenceDecs, bitReader, decodeSyncAsmContext) {
	var (
		b       realBlock
		prev    [3]int
		n, lits int
	)
	if oneRefill {
		b, prev, n, lits = readBlock(tb, "block1525.flate", 0x740001, 0x2300800107, 0x7fd00a00b05, 42891), [3]int{2009476, 797934, 2994405}, 1525, 1498
	} else {
		b, prev, n, lits = readBlock(tb, "block3478.flate", 0x1b20001, 0x800900004, 0x1ffffd00081502, 92535), [3]int{895243, 2104056, 2119329}, 3478, 3628
	}
	ctx := decodeSyncAsmContext{
		llTable: b.tab.ll, mlTable: b.tab.ml, ofTable: b.tab.of, llState: b.ll, mlState: b.ml, ofState: b.of,
		iteration: n - 1, litRemain: lits + 7, literals: make([]byte, lits+7, lits+64), windowSize: 8 << 20,
	}
	check.Fill(check.NewRand(1), ctx.literals)
	return sequenceDecs{prevOffset: prev}, *newReader(b.in, b.left, 0), ctx
}

func TestFixture(t *testing.T) {
	rec := check.Open(t)
	last := [3]int{2425606, 457831, 650681} // as listed by upstream
	if oneRefill {
		last = [3]int{3699453, 99763, 3377}
	}
	const start = 4 << 20
	whole := make([]byte, start+1<<18)
	check.Fill(check.NewRand(3), whole[:start])
	check.Each(t, impls, func(im check.Impl[optFn]) {
		s, br, ctx := fixture(t)
		clear(whole[start:])
		ctx.out, ctx.outPosition = whole[:start], start
		c := rec.Case(im.Name, "real", br.in, ctx.llTable, ctx.mlTable, ctx.ofTable, ctx.literals)
		got := im.Fn(&s, &br, &ctx)
		if got != 0 || s.prevOffset != last || br.cursor != 0 || br.bitsRead != 64 {
			t.Fatalf("%s: code %d, prevOffset %v, cursor %d, bitsRead %d", im.Name, got, s.prevOffset, br.cursor, br.bitsRead)
		}
		c.Out(got, whole[start:ctx.outPosition], ctx.outPosition, ctx.litPosition, ctx.litRemain, s.seqSize, s.prevOffset, br.value)
	})
}

// BenchmarkOpt decodes blocks with the code frequencies of typical files. The bits
// are random and there are many blocks, so the branches cannot be learned.
func BenchmarkOpt(b *testing.B) {
	type block struct { // what differs between the blocks
		br         bitReader
		ll, ml, of uint64
	}
	const before = 4 << 20 // output of earlier blocks
	whole := make([]byte, before+1<<20)
	rng := check.NewRand(1)
	check.Fill(rng, whole[:before])
	literals := make([]byte, 1<<18)
	check.Fill(rng, literals)
	bench := func(label string, n int, prev [3]int, ctx decodeSyncAsmContext, blocks []block) {
		total := 0
		for _, x := range blocks { // a block that needs more than the 4 MB is not typical
			s, br, c := sequenceDecs{prevOffset: prev}, x.br, ctx
			c.llState, c.mlState, c.ofState, c.iteration = x.ll, x.ml, x.of, n-1
			c.out, c.outPosition, c.litRemain, c.literals = slices.Clone(whole)[:before], before, 1<<18-64, literals[:1<<18-64]
			if code, _ := refSync(&s, &br, &c, nil); code != 0 {
				b.Fatal(label, ": reference returns ", code)
			}
			total += c.outPosition - before
		}
		ctx.out, ctx.literals = whole[:before], literals[:1<<18-64]
		check.Bench(b, impls, label, total/len(blocks), func(fn optFn, N int) {
			var s sequenceDecs
			var br bitReader // outside the loop: it is allocated
			ctx := ctx
			for i := 0; i < N; i++ {
				x := &blocks[i%len(blocks)]
				br = x.br
				ctx.llState, ctx.mlState, ctx.ofState = x.ll, x.ml, x.of
				ctx.iteration, ctx.litRemain, ctx.outPosition = n-1, 1<<18-64, before
				s.prevOffset, s.seqSize = prev, 0
				if code := fn(&s, &br, &ctx); code != 0 {
					b.Fatal("error code ", code)
				}
			}
		})
	}
	for _, x := range []struct {
		name string
		n    int
	}{{"source", 2000}, {"binary", 2000}, {"json", 2000}, {"xml", 2000}, {"source", 8}, {"source", 24}, {"source", 64}, {"source", 500}} {
		rng, tab := check.NewRand(1), usedTables(x.name)
		blocks := make([]block, max(4, 8000/x.n))
		for i := range blocks {
			in := randomStream(rng, 7*x.n)
			left := 8*len(in) - 1 - rng.IntN(30)
			ctx := decodeSyncAsmContext{llTable: tab.ll, mlTable: tab.ml, ofTable: tab.of, iteration: x.n - 1, litRemain: 1 << 40,
				llState: uint64(tab.ll[rng.IntN(256)]), mlState: uint64(tab.ml[rng.IntN(512)]), ofState: uint64(tab.of[rng.IntN(256)])}
			// The stream of a block ends with the last sequence.
			c, br := ctx, newReader(in, left, 0)
			if code, _ := refSync(&sequenceDecs{prevOffset: [3]int{1, 4, 8}}, br, &c, &[]seqVals{}); code != 0 {
				b.Fatal(x.name, ": reference returns ", code)
			}
			rest := 8*br.cursor + 64 - int(br.bitsRead)
			blocks[i] = block{*newReader(dropLow(in, rest), left-rest, 0), ctx.llState, ctx.mlState, ctx.ofState}
		}
		bench(fmt.Sprintf("%s_n=%d", x.name, x.n), x.n, [3]int{1, 4, 8}, decodeSyncAsmContext{llTable: tab.ll, mlTable: tab.ml, ofTable: tab.of, windowSize: 8 << 20}, blocks)
	}
	s, br, ctx := fixture(b)
	n := ctx.iteration + 1
	bench(fmt.Sprintf("real_n=%d", n), n, s.prevOffset, ctx, []block{{br, ctx.llState, ctx.mlState, ctx.ofState}})
}
