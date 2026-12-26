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

type portFn = func(*sequenceDecs, *bitReader, *decodeSyncAsmContext) int

// portOther is the arm64 version of klauspost/compress, for the benchmark.
var portOther portFn

// portSlack is the room that the amd64 original needs after output and literals. It
// leaves garbage there, so only the defined part of the output is compared.
const portSlack = 16

type portSeq struct{ ll, ml, mo int }

// refBits and refDecodeSync follow seqdec_generic.go of klauspost/compress/zstd,
// with the error codes and the write-back rules of the assembly.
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

// refRejected is returned instead of an error code when literal length bits are
// missing: the assembly then goes on with garbage and either finds an error later
// or returns 0 with bitsRead > 64.
const refRejected = -1

// refCopy appends the literals and refMatch the match of one sequence, byte by byte.
func refCopy(out []byte, t int, literals []byte) {
	for i, x := range literals {
		out[t+i] = x
	}
}

func refMatch(out []byte, t int, hist []byte, q portSeq) {
	for i := 0; i < q.ml; i++ {
		if v := q.mo - t; v > 0 {
			out[t] = hist[len(hist)-v]
		} else {
			out[t] = out[t-q.mo]
		}
		t++
	}
}

// refCopyFast and refMatchFast are the copies of seqdec_generic.go, for the benchmark.
func refCopyFast(out []byte, t int, literals []byte) { copy(out[t:], literals) }

func refMatchFast(out []byte, t int, hist []byte, q portSeq) {
	if v := q.mo - t; v > 0 {
		start := len(hist) - v
		if q.ml <= v {
			copy(out[t:], hist[start:start+q.ml])
			return
		}
		copy(out[t:], hist[start:])
		t += v
		q.ml -= v
	}
	start := t - q.mo
	if q.ml <= q.mo {
		copy(out[t:], out[start:start+q.ml])
		return
	}
	src := out[start : start+q.ml]
	dst := out[t:]
	dst = dst[:len(src)]
	for i := range src {
		dst[i] = src[i]
	}
}

func refDecodeSync(s *sequenceDecs, br *bitReader, ctx *decodeSyncAsmContext) int {
	code, _ := refSync(s, br, ctx, refCopy, refMatch, nil)
	return code
}

// refSync decodes and executes. If seqs is not nil it only collects the sequences.
// It returns the error code and the position reached in the output.
func refSync(s *sequenceDecs, br *bitReader, ctx *decodeSyncAsmContext, copyLit func([]byte, int, []byte), match func([]byte, int, []byte, portSeq), seqs *[]portSeq) (int, int) {
	in, bs := br.in, refBits{br.value, br.cursor, br.bitsRead}
	prev0, prev1, prev2 := s.prevOffset[0], s.prevOffset[1], s.prevOffset[2]
	llTable, mlTable, ofTable := ctx.llTable, ctx.mlTable, ctx.ofTable
	llState, mlState, ofState := decSymbol(ctx.llState), decSymbol(ctx.mlState), decSymbol(ctx.ofState)
	litRemain, seqSize, lit, t := ctx.litRemain, s.seqSize, 0, ctx.outPosition
	out := ctx.out[:cap(ctx.out)]
	n := ctx.iteration + 1
	code, i, mid := 0, 0, 0
	for i = 0; i < n; i++ {
		var v int
		bs = bs.fill(in)
		if bs.bitsRead > 64 {
			code = 6
			break
		}
		moB := uint8(ofState >> 8)
		bs, v = bs.get(moB)
		mo := int(ofState>>32) + v
		bs = bs.fill(in)
		bs, v = bs.get(uint8(mlState >> 8))
		ml := int(mlState>>32) + v
		if bs.bitsRead > 64 {
			code = 6
			break
		}
		if i == n-1 {
			mid = 8*bs.cursor + 64 - int(bs.bitsRead)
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
		seqSize += ll + ml
		litRemain -= ll
		if litRemain < 0 {
			code, ctx.ll = 4, ll
			break
		}
		if ml > 0x20002 {
			code, ctx.ml = 2, ml
			break
		}
		if mo == 0 && ml > 0 {
			code, ctx.ml = 1, ml
			break
		}
		if seqs != nil {
			*seqs = append(*seqs, portSeq{ll, ml, mo})
		} else {
			if t+ll+ml > len(out) {
				code, ctx.ll, ctx.ml, ctx.outPosition = 5, ll, ml, t
				break
			}
			copyLit(out, t, ctx.literals[lit:lit+ll])
			t += ll
			lit += ll
			if mo < 0 || mo > t+len(ctx.history) || mo > ctx.windowSize {
				code, ctx.mo, ctx.outPosition = 3, mo, t
				break
			}
			match(out, t, ctx.history, portSeq{ll, ml, mo})
			t += ml
		}
		if i == n-1 {
			continue
		}
		bs = bs.fill(in)
		bs, v = bs.get(uint8(llState))
		llState = llTable[int(uint16(llState>>16))+v]
		bs, v = bs.get(uint8(mlState))
		mlState = mlTable[int(uint16(mlState>>16))+v]
		bs, v = bs.get(uint8(ofState))
		ofState = ofTable[int(uint16(ofState>>16))+v]
	}
	ctx.iteration = n - 1 - i
	ctx.litRemain, s.seqSize = litRemain, seqSize
	s.prevOffset = [3]int{prev0, prev1, prev2}
	if code != 0 {
		return code, t
	}
	ctx.outPosition, ctx.litPosition = t, lit
	// The assembly always refills to the last byte boundary, the last time after
	// the match length.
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

// portTables is a set of tables; kind selects the distribution. minML 0 adds matches
// that are shorter than the format allows.
type portTables struct{ ll, ml, of []decSymbol }

func newPortTables(rng *rand.Rand, kind, minML int, alloc func(n int) []decSymbol) (t portTables) {
	ll, ml, of := refCodes()
	small := func(c []refCode, k int) func() refCode { // small codes are frequent
		return func() refCode { return c[min(rng.IntN(len(c)), rng.IntN(len(c)), rng.IntN(k))] }
	}
	any := func(c []refCode) func() refCode { return func() refCode { return c[rng.IntN(len(c))] } }
	if minML == 0 {
		ml = append([]refCode{{0, 0}, {0, 1}, {1, 0}, {2, 0}}, ml[:44]...)
	}
	logs := [3]int{5 + rng.IntN(5), 5 + rng.IntN(5), 5 + rng.IntN(4)}
	pl, pm, po := small(ll[:27], 27), small(ml[:44], 44), any(of[:11])
	switch kind {
	case 1: // repeat offsets, half of them without literals
		pl, po = small(ll, 3), small(of, 4)
	case 2: // around 56 bits per sequence: all codes differ, so the states need 9, 9 and 8 bits
		logs = [3]int{9, 9, 8}
		other := func(base, bits uint8) func() refCode {
			return func() refCode {
				return refCode{uint32(base) + rng.Uint32N(400), bits + uint8(rng.IntN(3))}
			}
		}
		pl, pm, po = other(0, 8), other(3, 9), other(3, 11)
	case 3: // RLE tables, often without any bits
		logs = [3]int{}
		pl, pm, po = small(ll, 24), small(ml, 40), small(of, 9)
	case 4: // matches that are too long, new offsets of 0
		pm = any(append([]refCode{{0x1fffe, 3}}, ml[:12]...))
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
		for _, size := range golden.Lens(40, 64, 100, 200) {
			for kind := 0; kind < 5 && size > 0; kind++ {
				if kind == 2 && size%3 != 0 {
					continue
				}
				buf := func(n int) []decSymbol { return golden.Buf[decSymbol](n) }
				tab := newPortTables(rng, kind, 3, buf)
				for k := 0; k < 8; k++ {
					codes[portCase(t, im, rec, recBMI2, rng, tab, size, kind, k)]++
				}
				tab = newPortTables(rng, kind, 3, buf)
				for k := 0; k < 4 && kind < 3; k++ { // too many sequences, to stop within the literal length
					codes[portCase(t, im, rec, recBMI2, rng, tab, size, kind, 2)]++
				}
			}
		}
		for _, c := range []int{0, 1, 2, 3, 4, 5, 6, refRejected} {
			if codes[c] < 5 {
				t.Errorf("result %d was tested only %d times", c, codes[c])
			}
		}
	})
}

// portCase decodes a random stream. Without recorders there is no room after the
// output and the literals.
func portCase(t *testing.T, im golden.Impl[portFn], rec, recBMI2 *golden.Recorder, rng *rand.Rand, tab portTables, size, kind, k int) int {
	stream := make([]byte, size)
	golden.Fill(rng, stream)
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
		if rec == nil { // 0 can lead to an offset of -1
			prev[rng.IntN(3)] = 0
		}
	}
	seqSize0 := rng.IntN(1000)

	// How many sequences does the stream hold?
	run := func(n int) (int, []portSeq, bitReader) {
		s, br, ctx, seqs := &sequenceDecs{prevOffset: prev}, portReader(stream, left, 0), ctx0, []portSeq{}
		ctx.iteration = n - 1
		code, _ := refSync(s, br, &ctx, nil, nil, &seqs)
		return code, seqs, *br
	}
	n, limit := 1, 20+size/4
	code, all, _ := run(limit)
	full := len(all)
	switch {
	case k == 0 && full > 0, k == 1 && full > 0: // the whole stream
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
	lits, pos, hist, window := 0, start, 0, 1
	for _, q := range all[:min(n, full)] {
		lits += q.ll
		pos += q.ll
		hist, window = max(hist, q.mo-pos), max(window, q.mo)
		pos += q.ml
	}
	extra := (k & 1) * rng.IntN(100)
	ctx0.litRemain = lits + extra
	capacity := min(pos+extra, 16000)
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
	slack := portSlack
	if rec == nil {
		slack = 0
	}
	ctx0.literals = golden.Place[byte](k, lits+extra+slack)
	golden.Fill(rng, ctx0.literals)
	ctx0.history = golden.Place[byte](k/2, hist)
	golden.Fill(rng, ctx0.history)
	whole := golden.Place[byte](k, capacity+slack)
	golden.Fill(rng, whole[:start])
	ctx0.out = whole[:start:capacity]
	ctx0.outPosition, ctx0.windowSize = start, window

	in := golden.Place[byte](k, len(stream))
	copy(in, stream)
	where := fmt.Sprintf("%s size=%d kind=%d k=%d n=%d left=%d", im.Name, size, kind, k, n, left)
	return portCall(t, im, rec, recBMI2, where, fmt.Sprint("n", size),
		sequenceDecs{prevOffset: prev, seqSize: seqSize0}, *portReader(in, left, rng.IntN(4)), ctx0, whole)
}

// portCall runs one implementation and the reference and compares everything they
// write. whole is the output with the room after it.
func portCall(t *testing.T, im golden.Impl[portFn], rec, recBMI2 *golden.Recorder, where, group string, s0 sequenceDecs, br0 bitReader, c0 decodeSyncAsmContext, whole []byte) int {
	t.Helper()
	s, br, c := s0, br0, c0
	wantS, wantBR, wantC := s0, br0, c0
	wantWhole := slices.Clone(whole)
	wantC.out = wantWhole[:len(c.out):cap(c.out)]
	want, reached := refSync(&wantS, &wantBR, &wantC, refCopy, refMatch, nil)

	inputs := []any{br.in, c.llTable, c.mlTable, c.ofTable, c.llState, c.mlState, c.ofState, c.iteration, c.litRemain, c.literals, c.history,
		whole[:c.outPosition], cap(c.out), c.outPosition, c.windowSize, s.prevOffset, s.seqSize, br.value, br.cursor, br.bitsRead}
	// After an overread the two amd64 versions go on with different garbage, so
	// that is recorded for BMI2 only.
	var r *golden.Case
	if rec != nil && want != refRejected {
		r = rec.Case(im.Name, group, inputs...)
	} else if rec != nil && im.Name != "amd64" {
		r = recBMI2.Case(im.Name, group, inputs...)
	}
	got := im.Fn(&s, &br, &c)

	seen := len(whole)
	if portSlack > 0 && rec != nil { // the original leaves garbage after the output
		seen = reached
	}
	compare := seen
	if want == refRejected {
		compare = reached
	}
	if d := golden.Diff(whole[:compare], wantWhole[:compare]); d != "" {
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
	if r != nil {
		r.Out(got, whole[:seen], c.iteration, c.litRemain, c.outPosition, c.litPosition, c.ll, c.ml, c.mo, s.seqSize, s.prevOffset, br.value, br.cursor, br.bitsRead)
	}
	return want
}

// portOne returns a call with one sequence, given by RLE tables.
func portOne(q portSeq, of refCode, start, hist, room int) (s sequenceDecs, br bitReader, c decodeSyncAsmContext, whole []byte) {
	entry := func(base int, bits uint8) []decSymbol {
		return []decSymbol{decSymbol(base)<<32 | decSymbol(bits)<<8}
	}
	s.prevOffset = [3]int{q.mo, 7, 9}
	c = decodeSyncAsmContext{
		llTable: entry(q.ll, 0), mlTable: entry(q.ml, 0), ofTable: entry(int(of.base), of.bits),
		litRemain: q.ll, literals: make([]byte, q.ll+portSlack), outPosition: start, windowSize: q.mo,
		history: golden.Buf[byte](hist),
	}
	c.llState, c.mlState, c.ofState = uint64(c.llTable[0]), uint64(c.mlTable[0]), uint64(c.ofTable[0])
	whole = golden.Buf[byte](room + portSlack)
	c.out = whole[:start:room]
	return s, *portReader(make([]byte, 9), 71, 0), c, whole
}

// TestPortOverlap covers all pairs of offset and match length up to two vectors,
// with the match in the output, in the history and across the border.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		for mo := 1; mo <= 66; mo++ {
			for ml := 3; ml <= 66; ml += 1 + (mo+ml)%7 {
				start := [...]int{mo - 1, mo * 5 >> 3, 0}[rng.IntN(3)]
				s, br, c, whole := portOne(portSeq{1, ml, mo}, refCode{0, 0}, start, max(mo-1-start, 0), start+1+ml)
				golden.Fill(rng, c.literals)
				golden.Fill(rng, c.history)
				golden.Fill(rng, whole[:start])
				where := fmt.Sprintf("%s mo=%d ml=%d start=%d", im.Name, mo, ml, start)
				if code := portCall(t, im, rec, nil, where, fmt.Sprint("mo", mo), s, br, c, whole); code != 0 {
					t.Fatalf("%s: code %d", where, code)
				}
			}
		}
		// the longest match and a longer one; error 2 comes before 5
		for _, ml := range []int{0x20002, 0x20003} {
			for _, room := range []int{1 + ml, ml} {
				s, br, c, whole := portOne(portSeq{1, ml, 3}, refCode{0, 0}, 0, 2, room)
				golden.Fill(rng, c.literals)
				golden.Fill(rng, c.history)
				want := 0
				if ml > 0x20002 {
					want = 2
				} else if room == ml {
					want = 5
				}
				if code := portCall(t, im, rec, nil, fmt.Sprintf("%s ml=%#x", im.Name, ml), "longest", s, br, c, whole); code != want {
					t.Fatalf("%s ml=%#x: code %d, want %d", im.Name, ml, code, want)
				}
			}
		}
	})
}

// TestPortFixture decodes a real block.
func TestPortFixture(t *testing.T) {
	if testing.Short() {
		t.Skip("4 MB of history")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		s, br, ctx := portFixture()
		golden.Fill(golden.NewRand(3), ctx.history)
		golden.Fill(golden.NewRand(4), ctx.literals)
		wantS, wantBR, wantC := s, br, ctx
		wantC.out = make([]byte, cap(ctx.out))
		want := refDecodeSync(&wantS, &wantBR, &wantC)
		got := im.Fn(&s, &br, &ctx)
		// prevOffset as listed by upstream; all bits have to be used
		if want != 0 || got != 0 || s.prevOffset != [3]int{2425606, 457831, 650681} || br.cursor != 0 || br.bitsRead != 64 ||
			ctx.outPosition != wantC.outPosition || ctx.litPosition != 3628 || s.seqSize != ctx.outPosition {
			t.Fatalf("%s: code %d %d, prevOffset %v, cursor %d, bitsRead %d, position %d %d", im.Name, got, want, s.prevOffset, br.cursor, br.bitsRead, ctx.outPosition, ctx.litPosition)
		}
		if d := golden.Diff(ctx.out[:ctx.outPosition], wantC.out[:ctx.outPosition]); d != "" {
			t.Fatalf("%s: %s", im.Name, d)
		}
	})
}

// portBench decodes one block repeatedly.
func portBench(b *testing.B, label string, s0 sequenceDecs, br0 bitReader, ctx0 decodeSyncAsmContext) {
	run := func(fn portFn, N int) {
		s, br, ctx := s0, br0, ctx0
		for i := 0; i < N; i++ {
			s.prevOffset = s0.prevOffset
			br = br0
			ctx.iteration, ctx.litRemain, ctx.outPosition = ctx0.iteration, ctx0.litRemain, 0
			if code := fn(&s, &br, &ctx); code != 0 {
				b.Fatal("error code ", code)
			}
		}
	}
	s, br, ctx := s0, br0, ctx0
	if code := refDecodeSync(&s, &br, &ctx); code != 0 {
		b.Fatal("error code ", code)
	}
	golden.Bench(b, impls, label, ctx.outPosition, run)
	golden.Ref(b, "go", label, ctx.outPosition, func(N int) {
		run(func(s *sequenceDecs, br *bitReader, ctx *decodeSyncAsmContext) int {
			code, _ := refSync(s, br, ctx, refCopyFast, refMatchFast, nil)
			return code
		}, N)
	})
	if portOther != nil {
		golden.Ref(b, "asm:klauspost", label, ctx.outPosition, func(N int) { run(portOther, N) })
	}
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(1)
	make1 := func(n int) []decSymbol { return make([]decSymbol, n) }
	typical, wide := newPortTables(rng, 0, 3, make1), newPortTables(rng, 2, 3, make1)
	for _, x := range []struct {
		label string
		n     int
		tab   portTables
	}{{"n=1", 1, typical}, {"n=4", 4, typical}, {"n=32", 32, typical}, {"n=256", 256, typical}, {"longest_codes_n=32", 32, wide}} {
		in := make([]byte, 16*x.n)
		golden.Fill(rng, in)
		s := sequenceDecs{prevOffset: [3]int{1, 4, 8}}
		ctx := decodeSyncAsmContext{
			llTable: x.tab.ll, mlTable: x.tab.ml, ofTable: x.tab.of,
			llState: uint64(x.tab.ll[1]), mlState: uint64(x.tab.ml[2]), ofState: uint64(x.tab.of[3]),
			iteration: x.n - 1, litRemain: 1 << 40, literals: make([]byte, 1<<20), out: make([]byte, 1<<20),
			history: make([]byte, 1<<16), windowSize: 1 << 16,
		}
		golden.Fill(rng, ctx.literals)
		golden.Fill(rng, ctx.history)
		portBench(b, x.label, s, *portReader(in, 8*len(in)-1, 0), ctx)
	}
	s, br, ctx := portFixture()
	golden.Fill(rng, ctx.history)
	portBench(b, "real_n=3478", s, br, ctx)
}
