// Origin: refDecode follows the plain Go code from klauspost/compress, zstd/seqdec_generic.go (BSD-3-Clause).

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

	upstream "plan9asm/amd64_arm64_opt/sequenceDecs_decode_56/linux_psiphon_tunnel_core/upstream"

	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(*sequenceDecs, *bitReader, *decodeAsmContext) int

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialSequenceDecs_decode_56_arm64)},
	{Name: "opt", Fn: sequenceDecs_decode_56_arm64},
}

const (
	// This version turns a previous offset of 0 into 1.
	zeroBecomesOne = true
	// The caller guarantees that a sequence has at most 56 bits, and the reader is
	// refilled once per sequence instead of twice.
	oneRefill = true
)

// refRejected is returned instead of an error code when bits are missing within a
// sequence: the assembly then goes on with garbage and either finds an error later
// or returns 0 with bitsRead > 64.
const refRejected = -1

// refDecode has the error codes and the write-back rules of the assembly.
func refDecode(s *sequenceDecs, br *bitReader, ctx *decodeAsmContext) int {
	in, bs := br.in, refBits{br.value, br.cursor, br.bitsRead}
	prev0, prev1, prev2 := s.prevOffset[0], s.prevOffset[1], s.prevOffset[2]
	llTable, mlTable, ofTable := ctx.llTable, ctx.mlTable, ctx.ofTable
	llState, mlState, ofState := decSymbol(ctx.llState), decSymbol(ctx.mlState), decSymbol(ctx.ofState)
	litRemain, seqSize := ctx.litRemain, s.seqSize
	seqs := ctx.seqs[:ctx.iteration+1]
	code, i, mid := 0, 0, 0
	for i = range seqs {
		var v int
		bs = bs.fill(in)
		if bs.bitsRead > 64 {
			code = 6
			break
		}
		if oneRefill && i == len(seqs)-1 {
			mid = 8*bs.cursor + 64 - int(bs.bitsRead)
		}
		moB := uint8(ofState >> 8)
		bs, v = bs.get(moB)
		mo := int(ofState>>32) + v
		bs = bs.fill(in)
		bs, v = bs.get(uint8(mlState >> 8))
		ml := int(mlState>>32) + v
		if bs.bitsRead > 64 {
			code = 6
			if oneRefill {
				code = refRejected
			}
			break
		}
		if !oneRefill && i == len(seqs)-1 {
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
				if temp == 0 && zeroBecomesOne {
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
	// The assembly refills to the last byte boundary.
	left := 8*bs.cursor + 64 - int(bs.bitsRead)
	br.cursor = max((mid+7)/8-8, 0)
	br.bitsRead = uint8(8*br.cursor + 64 - left)
	if len(in) >= 8 {
		br.value = binary.LittleEndian.Uint64(in[br.cursor:])
	} else {
		br.value = bs.value
	}
	return 0
}

// newTables returns random valid tables; kind selects the distribution.
func newTables(rng *rand.Rand, kind int) (t tables) {
	ll, ml, of := refCodes()
	small := func(c []refCode, k int) func(int) refCode { // small codes are frequent
		return func(int) refCode { return c[min(rng.IntN(len(c)), rng.IntN(len(c)), rng.IntN(k))] }
	}
	any := func(c []refCode) func(int) refCode { return func(int) refCode { return c[rng.IntN(len(c))] } }
	logs := [3]int{5 + rng.IntN(5), 5 + rng.IntN(5), 5 + rng.IntN(4)}
	pl, pm, po := small(ll, len(ll)), small(ml, len(ml)), any(of[:26])
	if oneRefill { // 17 state bits, so 39 are left
		logs = [3]int{5 + rng.IntN(2), 5 + rng.IntN(2), 5}
		pl, pm, po = small(ll[:28], 28), small(ml[:44], 44), any(of[:23])
	}
	switch kind {
	case 1: // repeat offsets, half of them without literals
		pl, po = small(ll, 3), small(of, 4)
	case 2: // as many bits as possible
		if oneRefill {
			logs = [3]int{6, 6, 5}
			pl, pm, po = any(ll[24:27]), any(ml[42:44]), any(of[20:25]) // 56 bits
		} else {
			logs = [3]int{9, 9, 8}
			pl, pm, po = any(ll[33:]), any(ml[50:]), any(of[29:])
		}
	case 3: // RLE tables, often without any bits
		logs = [3]int{}
		pl, pm, po = small(ll, 20), small(ml, 40), small(of, 5)
	case 4: // matches that are empty or too long, new offsets of 0
		pm = any(append([]refCode{{0x1fffe, 3}, {0, 0}, {0, 0}, {0, 1}}, ml[:12]...))
		pl, po = small(ll, 4), any(append([]refCode{{0, 2}}, of[:4]...))
	case 5: // Now and then a sequence with more than 56 bits: the codes with many extra bits
		// all differ, so the states need 9, 9 and 8 bits. The lengths stay small: if they add up
		// to more than a block, everything takes the slow path.
		logs = [3]int{9, 9, 8}
		mix := func(low []refCode, base uint32, bits, percent int) func(int) refCode {
			return func(int) refCode {
				if rng.IntN(100) < percent {
					return refCode{base + rng.Uint32N(400), uint8(bits + rng.IntN(3))}
				}
				return low[rng.IntN(len(low))]
			}
		}
		high := 20 + rng.IntN(30)
		pl, pm, po = mix(ll[:8], 0, 9, high), mix(ml[:24], 3, 9, high), mix(of[:9], 3, 14, high)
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
		for _, size := range check.Lens(40, 64, 100, 300) {
			for kind := 0; kind < 5 && size > 0; kind++ {
				for round := 0; round < 2; round++ {
					tab := newTables(rng, kind)
					for k := 0; k < 6; k++ {
						codes[oneCase(t, im, rec, rng, tab, size, kind, k)]++
					}
				}
			}
		}
		for i := 0; i < 96 && !oneRefill; i++ {
			codes[oneCase(t, im, rec, rng, newTables(rng, 5), 600, 5, i%6)]++
		}
		for _, c := range []int{0, 1, 2, 4, 6, refRejected} {
			if codes[c] < 20 && !check.Varied() { // other random inputs may reach a rare result less often
				t.Errorf("result %d was tested only %d times", c, codes[c])
			}
		}
	})
}

func oneCase(t *testing.T, im check.Impl[optFn], rec *check.Recorder, rng *rand.Rand, tab tables, size, kind, k int) int {
	stream := randomStream(rng, size)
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
		s, br, ctx := &sequenceDecs{prevOffset: prev}, newReader(stream, left, 0), ctx0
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
	case code == 6 || code == refRejected || code == 0:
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
	ctx0.litRemain = lit + [...]int{0, 1, 0, 1, 0, 1000}[k]*rng.IntN(100)
	if k == 3 && kind != 4 { // not enough literals
		ctx0.litRemain = -1
		for _, q := range all[:1+rng.IntN(n)] {
			ctx0.litRemain += q.ll
		}
	}
	ctx0.iteration = n - 1

	in := check.Place[byte](k, len(stream))
	copy(in, stream)
	s := &sequenceDecs{prevOffset: prev, seqSize: seqSize0}
	br := newReader(in, left, rng.IntN(4))
	br0 := *br
	c := ctx0
	c.seqs = check.Place[seqVals](k, n)

	wantS, wantBR, wantC := *s, *br, c
	wantC.seqs = slices.Clone(c.seqs)
	want := refDecode(&wantS, &wantBR, &wantC)

	r := rec.Case(im.Name, fmt.Sprint("n", size), in, tab.ll, tab.ml, tab.of, c.llState, c.mlState, c.ofState, c.iteration, c.litRemain, s.prevOffset, s.seqSize, br.value, br.cursor, br.bitsRead)
	got := im.Fn(s, br, &c)
	where := fmt.Sprintf("%s size=%d kind=%d k=%d n=%d left=%d", im.Name, size, kind, k, n, left)
	if br.in == nil || &br.in[0] != &in[0] {
		t.Fatalf("%s: br.in was changed", where)
	}
	if want == refRejected {
		if got == 0 && br.bitsRead <= 64 {
			t.Fatalf("%s: overread not reported", where)
		}
		if d := check.Diff(c.seqs[:n-1-wantC.iteration], wantC.seqs[:n-1-wantC.iteration]); d != "" {
			t.Fatalf("%s: %s", where, d)
		}
	} else {
		if d := check.Diff(written(got, &c), written(want, &wantC)); d != "" {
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
	r.Out(got, written(got, &c), c.iteration, c.litRemain, s.seqSize, s.prevOffset, br.value, br.cursor, br.bitsRead)
	return want
}

// written returns the sequences that are defined: with the errors 1, 2 and 4 the last
// one is the bad one. What follows is not used by the caller.
func written(code int, c *decodeAsmContext) []seqVals {
	n := len(c.seqs) - 1 - c.iteration
	if code != 0 && code != 6 {
		n++
	}
	return c.seqs[:n]
}

// fixture returns a real block with a few thousand sequences.
func fixture(tb testing.TB) (sequenceDecs, bitReader, decodeAsmContext) {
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
	ctx := decodeAsmContext{
		llTable: b.tab.ll, mlTable: b.tab.ml, ofTable: b.tab.of, llState: b.ll, mlState: b.ml, ofState: b.of,
		iteration: n - 1, seqs: make([]seqVals, n), litRemain: lits + 7,
	}
	return sequenceDecs{prevOffset: prev}, *newReader(b.in, b.left, 0), ctx
}

func TestFixture(t *testing.T) {
	rec := check.Open(t)
	last := [3]int{2425606, 457831, 650681} // as listed by upstream
	if oneRefill {
		last = [3]int{3699453, 99763, 3377}
	}
	check.Each(t, impls, func(im check.Impl[optFn]) {
		s, br, ctx := fixture(t)
		c := rec.Case(im.Name, "real", br.in, ctx.llTable, ctx.mlTable, ctx.ofTable)
		got := im.Fn(&s, &br, &ctx)
		if got != 0 || s.prevOffset != last || br.cursor != 0 || br.bitsRead != 64 {
			t.Fatalf("%s: code %d, prevOffset %v, cursor %d, bitsRead %d", im.Name, got, s.prevOffset, br.cursor, br.bitsRead)
		}
		c.Out(got, ctx.seqs, ctx.iteration, ctx.litRemain, s.seqSize, s.prevOffset, br.value)
	})
}

// BenchmarkOpt decodes blocks with the code frequencies of typical files. The bits
// are random and change from call to call, so the branches cannot be learned.
func BenchmarkOpt(b *testing.B) {
	type start struct { // what differs between the blocks
		br         bitReader
		ll, ml, of uint64
	}
	bench := func(label string, ctx decodeAsmContext, blocks []start) {
		n := len(ctx.seqs)
		check.Bench(b, impls, label, 24*n, func(fn optFn, N int) {
			var s sequenceDecs
			var br bitReader // outside the loop: it is allocated
			ctx := ctx
			for i := 0; i < N; i++ {
				x := &blocks[i%len(blocks)]
				br = x.br
				ctx.llState, ctx.mlState, ctx.ofState = x.ll, x.ml, x.of
				ctx.iteration, ctx.litRemain = n-1, 1<<40
				s.prevOffset, s.seqSize = [3]int{1, 4, 8}, 0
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
		blocks := make([]start, max(2, 4000/x.n)) // enough that the branch predictor does not learn them
		for i := range blocks {
			in := randomStream(rng, 7*x.n)
			left := 8*len(in) - 1 - rng.IntN(30)
			ctx := decodeAsmContext{llTable: tab.ll, mlTable: tab.ml, ofTable: tab.of, seqs: make([]seqVals, x.n), iteration: x.n - 1, litRemain: 1 << 40,
				llState: uint64(tab.ll[rng.IntN(256)]), mlState: uint64(tab.ml[rng.IntN(512)]), ofState: uint64(tab.of[rng.IntN(256)])}
			// The stream of a block ends with the last sequence.
			c, br := ctx, newReader(in, left, 0)
			if code := refDecode(&sequenceDecs{prevOffset: [3]int{1, 4, 8}}, br, &c); code != 0 {
				b.Fatal(x.name, ": reference returns ", code)
			}
			rest := 8*br.cursor + 64 - int(br.bitsRead)
			blocks[i] = start{*newReader(dropLow(in, rest), left-rest, 0), ctx.llState, ctx.mlState, ctx.ofState}
		}
		bench(fmt.Sprintf("%s_n=%d", x.name, x.n), decodeAsmContext{llTable: tab.ll, mlTable: tab.ml, ofTable: tab.of, seqs: make([]seqVals, x.n)}, blocks)
	}
	_, br, ctx := fixture(b)
	bench(fmt.Sprintf("real_n=%d", len(ctx.seqs)), ctx, []start{{br, ctx.llState, ctx.mlState, ctx.ofState}})
}
