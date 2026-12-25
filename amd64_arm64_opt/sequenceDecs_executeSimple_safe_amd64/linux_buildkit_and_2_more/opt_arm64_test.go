package zstd

import (
	"compress/flate"
	"encoding/binary"
	"fmt"
	"io"
	"math/bits"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
	"unsafe"

	upstream "plan9asm/amd64_arm64_opt/sequenceDecs_executeSimple_safe_amd64/linux_buildkit_and_2_more/upstream"

	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(ctx *executeAsmContext) bool

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialSequenceDecs_executeSimple_safe_arm64)},
	{Name: "opt", Need: "sve", Fn: sequenceDecs_executeSimple_safe_arm64},
}

const (
	// The safe version does not touch anything after the output and the literals; the
	// other one of the original needs this room there.
	safe  = true
	slack = 0
	// The original has code to prefetch the sources of the matches.
	hasPrefetch = false
)

// refExecute follows the format definition byte by byte.
func refExecute(ctx *executeAsmContext) bool {
	if len(ctx.seqs) == 0 {
		return true
	}
	out, t, lit := ctx.out, ctx.outPosition, 0
	ok := true
	for ctx.seqIndex < len(ctx.seqs) {
		q := ctx.seqs[ctx.seqIndex]
		copy(out[t:t+q.ll], ctx.literals[lit:])
		t += q.ll
		lit += q.ll
		if q.mo > t+len(ctx.history) || q.mo > ctx.windowSize {
			ok = false
			break
		}
		for range q.ml {
			if v := q.mo - t; v > 0 {
				out[t] = ctx.history[len(ctx.history)-v]
			} else {
				out[t] = out[t-q.mo]
			}
			t++
		}
		ctx.seqIndex++
	}
	ctx.outPosition, ctx.litPosition = t, lit
	return ok
}

// someLen returns a length that is often at the edge of a vector.
func someLen(rng *rand.Rand, lo, usual int) int {
	switch rng.IntN(16) {
	case 0, 1:
		return max(lo, 14+rng.IntN(5))
	case 2:
		return max(lo, 30+rng.IntN(5))
	case 3:
		return max(lo, 62+rng.IntN(5))
	case 4:
		return lo + rng.IntN(200)
	case 5, 6, 7:
		return lo
	default:
		return lo + rng.IntN(usual)
	}
}

// newExec returns a call with n sequences. If bad is not 0, the sequence at index stop has
// an offset that is too large by bad.
func newExec(rng *rand.Rand, k, n, usual, stop, bad int) executeAsmContext {
	hist := [...]int{0, 0, rng.IntN(40), 60 + rng.IntN(300)}[rng.IntN(4)]
	t := [...]int{0, rng.IntN(40), 40 + rng.IntN(100)}[rng.IntN(3)]
	window := 1 << 20
	switch rng.IntN(6) {
	case 0:
		window = 1 + rng.IntN(80)
	case 1:
		window = 80 + rng.IntN(300)
	}
	c := executeAsmContext{outPosition: t, windowSize: window, litPosition: 77, prefetch: hasPrefetch && k%3 == 0}
	c.seqs = check.Place[seqVals](k, n)
	c.seqIndex = rng.IntN(3) * rng.IntN(n) / 2
	stop = max(stop, c.seqIndex)
	for i := range c.seqs[:c.seqIndex] { // must be skipped
		c.seqs[i] = seqVals{1 << 40, 1 << 40, 1 << 40}
	}
	lits := 0
	for i := c.seqIndex; i < n; i++ {
		q := seqVals{ll: someLen(rng, 0, usual), ml: someLen(rng, 3, usual)}
		t += q.ll
		limit := min(t+hist, window)
		if limit == 0 {
			q.ll++
			t++
			limit = 1
		}
		switch rng.IntN(8) {
		case 0: // likely to overlap
			q.mo = 1 + rng.IntN(min(limit, 70))
		case 1: // near the largest one
			q.mo = limit - rng.IntN(min(limit, 40))
		case 2: // around the start of the output
			q.mo = min(limit, max(1, t-2+rng.IntN(70)))
		case 3: // no gap between source and destination
			q.mo = min(limit, max(1, q.ml-1+rng.IntN(3)))
		default:
			q.mo = 1 + rng.IntN(limit)
		}
		if i == stop && bad != 0 {
			q.mo = limit + bad
		}
		lits += q.ll
		t += q.ml
		c.seqs[i] = q
	}
	rest := rng.IntN(2) * rng.IntN(40) // literals after the last sequence
	c.literals = check.Place[byte](k/2, lits+rest+slack)[:lits+rest]
	check.Fill(rng, c.literals)
	c.history = check.Place[byte](k, hist)
	check.Fill(rng, c.history)
	c.out = check.Place[byte](k/2, t+rest+slack)
	check.Fill(rng, c.out)
	c.out = c.out[:t+rest]
	return c
}

// call runs fn and compares it with the reference.
func call(t *testing.T, where string, im check.Impl[optFn], rec *check.Recorder, group string, x executeAsmContext) *executeAsmContext {
	t.Helper()
	ctx, want := new(executeAsmContext), x
	*ctx = x
	whole := x.out[:len(x.out)+slack]
	wantWhole := slices.Clone(whole)
	want.out = wantWhole[:len(x.out)]
	wantOK := refExecute(&want)
	c := rec.Case(im.Name, group, ctx.seqs, ctx.seqIndex, ctx.out[:ctx.outPosition], len(ctx.out), ctx.history, ctx.literals, ctx.windowSize, ctx.prefetch)
	ok := im.Fn(ctx)
	if b := *(*byte)(unsafe.Pointer(&ok)); b > 1 {
		t.Fatalf("%s: result %d is not a bool", where, b)
	}
	// The original leaves garbage after the output, except for the safe version. The
	// new code does not, except after a bad offset.
	seen := want.outPosition
	if wantOK && (safe || im.Name == "opt") {
		seen = len(whole)
	}
	if d := check.Diff(whole[:seen], wantWhole[:seen]); d != "" {
		t.Fatalf("%s: %s\nposition %d history %d seqs %v", where, d, x.outPosition, len(x.history), ctx.seqs[x.seqIndex:min(x.seqIndex+20, len(ctx.seqs))])
	}
	if ok != wantOK || ctx.seqIndex != want.seqIndex || ctx.outPosition != want.outPosition || ctx.litPosition != want.litPosition {
		t.Fatalf("%s: got %v %d %d %d, want %v %d %d %d", where, ok, ctx.seqIndex, ctx.outPosition, ctx.litPosition,
			wantOK, want.seqIndex, want.outPosition, want.litPosition)
	}
	if len(ctx.seqs) != len(x.seqs) || len(ctx.out) != len(x.out) || len(ctx.history) != len(x.history) ||
		len(ctx.literals) != len(x.literals) || ctx.windowSize != x.windowSize || ctx.prefetch != x.prefetch {
		t.Fatalf("%s: other fields of the context were changed", where)
	}
	c.Out(ok, whole[:want.outPosition], ctx.seqIndex, ctx.outPosition, ctx.litPosition)
	return ctx
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1)
		for i := range 1500 {
			n, usual, bad := 1+rng.IntN(1+i%13), 33, 0
			if i%5 == 0 {
				n = 1 + rng.IntN(150)
			}
			if i%3 == 0 {
				usual = 12 // mostly the short lengths of the fast path
			}
			if i%8 >= 6 {
				bad = 1 + rng.IntN(3)*rng.IntN(100)
			}
			x := newExec(rng, i, n, usual, rng.IntN(n), bad)
			ctx := call(t, fmt.Sprintf("%s case %d", im.Name, i), im, rec, fmt.Sprint("i", i/50), x)
			if done := ctx.seqIndex == len(ctx.seqs); done != (bad == 0) {
				t.Fatalf("%s case %d: stopped at %d of %d sequences", im.Name, i, ctx.seqIndex, len(ctx.seqs))
			}
		}
		// no sequences: nothing is written back
		ctx := check.New[executeAsmContext](1)
		*ctx = executeAsmContext{seqIndex: 3, outPosition: 5, litPosition: 7}
		c := rec.Case(im.Name, "empty", ctx.seqIndex)
		if ok := im.Fn(ctx); *(*byte)(unsafe.Pointer(&ok)) != 1 || ctx.seqIndex != 3 || ctx.outPosition != 5 || ctx.litPosition != 7 {
			t.Fatalf("%s: no sequences: %v %+v", im.Name, ok, *ctx)
		}
		c.Out(ctx.seqIndex, ctx.outPosition, ctx.litPosition)
	})
}

// TestOverlap covers all pairs of offset and match length up to two vectors, with the
// match in the output, in the history and across the border; as the last sequence and
// with others after it.
func TestOverlap(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(2)
		for mo := 1; mo <= 66; mo++ {
			fresh := make([]byte, mo+200+slack)
			check.Fill(rng, fresh)
			for ml := 3; ml <= 100; ml += 1 + (mo+ml)%7 {
				for _, start := range []int{mo - 1, (mo * 5 >> 3) - 1, 0} { // one literal follows
					if start < 0 {
						continue
					}
					seqs := []seqVals{{1, ml, mo}}
					total := 1 + ml
					if (mo+ml)%2 == 0 { // 77 bytes more
						seqs = append(seqs, seqVals{70, 7, 1})
						total += 77
					}
					hist, whole := check.Buf[byte](mo), check.Buf[byte](len(fresh))
					check.Fill(rng, hist)
					lits := check.Place[byte](ml, seqsLits(seqs)+slack)
					check.Fill(rng, lits)
					copy(whole, fresh)
					o := whole[len(whole)-start-total-slack:]
					call(t, fmt.Sprintf("%s mo=%d ml=%d start=%d", im.Name, mo, ml, start), im, rec, fmt.Sprint("mo", mo), executeAsmContext{
						seqs: seqs, out: o[:len(o)-slack], history: hist, literals: lits[:len(lits)-slack], outPosition: start, windowSize: mo})
				}
			}
		}
	})
}

func seqsLits(seqs []seqVals) (n int) {
	for _, q := range seqs {
		n += q.ll
	}
	return
}

// fixture returns the sequences of a real block with 3478 sequences, taken from
// zstd/testdata/seqs-want.zip of klauspost/compress (BSD-3-Clause).
func fixture(tb testing.TB) []seqVals {
	f, err := os.Open("testdata/seqs3478.flate")
	if err != nil {
		tb.Fatal(err)
	}
	defer f.Close()
	raw, err := io.ReadAll(flate.NewReader(f))
	if err != nil {
		tb.Fatal(err)
	}
	next := func() int {
		v, n := binary.Uvarint(raw)
		raw = raw[n:]
		return int(v)
	}
	seqs := make([]seqVals, 3478)
	for i := range seqs {
		seqs[i].ll = next()
	}
	for i := range seqs {
		seqs[i].ml = next()
	}
	for i := range seqs {
		seqs[i].mo = next()
	}
	return seqs
}

// usage has histograms of the length and offset codes in blocks of typical files.
var usage = map[string][3][]int{
	"source": {
		{8516, 1288, 631, 430, 308, 167, 97, 70, 44, 30, 23, 12, 7, 3, 5, 2, 7, 2, 3, 1},
		{0, 40, 1902, 1244, 696, 1951, 1290, 963, 690, 562, 385, 289, 221, 208, 168, 136, 107, 79, 89, 89, 56, 44, 38, 29, 33, 45, 16, 26, 18, 21, 9, 10, 27, 16, 16, 13, 13, 14, 19, 24, 20, 8, 13, 9},
		{270, 0, 20, 18, 143, 397, 535, 612, 578, 635, 678, 751, 857, 959, 974, 892, 971, 1119, 725, 512}},
	"binary": {
		{2966, 2154, 1400, 782, 466, 347, 298, 341, 224, 153, 123, 105, 78, 74, 72, 48, 95, 66, 50, 38, 67, 20, 43, 13, 8, 4},
		{0, 562, 2512, 1298, 679, 1461, 824, 589, 348, 274, 217, 147, 100, 121, 116, 57, 52, 42, 38, 57, 44, 40, 25, 31, 28, 26, 26, 11, 13, 25, 30, 14, 31, 31, 18, 13, 24, 13, 29, 18, 18, 6, 17, 9, 0, 1},
		{2429, 0, 20, 51, 105, 203, 312, 329, 326, 409, 430, 484, 532, 607, 696, 871, 898, 650, 456, 190}},
	"json": {
		{1909, 183, 33, 30, 21, 7, 14, 7, 7, 6, 6, 4, 7, 12, 43, 7, 12, 7, 6, 5, 13, 9, 11, 6, 35, 5},
		{0, 15, 116, 52, 37, 99, 98, 125, 125, 70, 95, 85, 48, 39, 47, 16, 18, 29, 43, 47, 49, 31, 35, 60, 41, 51, 40, 27, 40, 27, 19, 59, 49, 49, 21, 28, 49, 56, 50, 39, 22, 88, 74, 105, 43, 49},
		{372, 0, 2, 4, 17, 141, 32, 47, 169, 159, 457, 170, 116, 105, 88, 83, 102, 131, 148, 62}},
	"xml": {
		{386, 1145, 677, 167, 160, 14, 13, 8, 6, 1, 1, 0, 1},
		{1, 35, 11, 2, 3, 4, 0, 0, 0, 4, 15, 43, 51, 115, 61, 135, 80, 64, 90, 47, 47, 55, 51, 255, 94, 9, 2, 6, 8, 113, 2, 24, 6, 8, 21, 124, 12, 205, 102, 61, 244, 98, 167, 79, 24, 1},
		{1198, 104, 0, 0, 0, 0, 0, 0, 1, 18, 15, 25, 45, 62, 132, 139, 284, 406, 146, 4}},
}

// typical returns n sequences with the lengths and offsets of a typical file, no offset
// is larger than reach plus the position in the output.
func typical(rng *rand.Rand, name string, n, reach int) []seqVals {
	extraLL := []uint8{1, 1, 1, 1, 2, 2, 3, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	extraML := []uint8{1, 1, 1, 1, 2, 2, 3, 3, 4, 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	length := func(code, plain int, extra []uint8) int {
		if code < plain {
			return code
		}
		v := plain
		for _, b := range extra[:code-plain] {
			v += 1 << b
		}
		return v + rng.IntN(1<<extra[code-plain])
	}
	pick := func(h []int) int {
		total := 0
		for _, x := range h {
			total += x
		}
		r := rng.IntN(total)
		for i, x := range h {
			if r -= x; r < 0 {
				return i
			}
		}
		panic("histogram")
	}
	u, seqs, t, prev := usage[name], make([]seqVals, n), 0, [3]int{1, 4, 8}
	for i := range seqs {
		q := seqVals{ll: length(pick(u[0]), 16, extraLL), ml: 3 + length(pick(u[1]), 32, extraML)}
		t += q.ll
		for {
			if code := pick(u[2]); code < 2 {
				q.mo = prev[rng.IntN(3)]
			} else {
				q.mo = 1<<code - 3 + rng.IntN(1<<code)
			}
			if q.mo <= t+reach && q.mo > 0 {
				break
			}
			if t+reach < 8 {
				q.ll += 8
				t += 8
			}
		}
		prev = [3]int{q.mo, prev[0], prev[1]}
		t += q.ml
		seqs[i] = q
	}
	return seqs
}

// BenchmarkOpt executes typical blocks. Label "typical/before": the history is in the same
// buffer before the block; "typical/history": it is a buffer of its own.
func BenchmarkOpt(b *testing.B) {
	type block struct {
		seqs       []seqVals
		size, lits int
	}
	const reach = 1 << 20
	bench := func(label string, separate, prefetch bool, reach, move int, blocks []block) {
		rng := check.NewRand(1)
		size, lits, total := 0, 0, 0
		for _, x := range blocks {
			size, lits, total = max(size, x.size), max(lits, x.lits), total+x.size
		}
		ctx := executeAsmContext{literals: make([]byte, lits, lits+32), windowSize: 1 << bits.Len(uint(reach)), prefetch: prefetch}
		whole := make([]byte, reach+move+size+32)
		check.Fill(rng, ctx.literals)
		check.Fill(rng, whole[:reach])
		start := reach
		if separate {
			ctx.history, whole, start = whole[:reach], make([]byte, size+32), 0
		}
		check.Bench(b, impls, label, total/len(blocks), func(fn optFn, N int) {
			ctx := ctx
			for i := 0; i < N; i++ {
				x := &blocks[i%len(blocks)]
				start := start
				if move > 0 { // always new sources, so that they are not in the cache
					start += i * 4160 % move
				}
				ctx.seqs, ctx.seqIndex, ctx.outPosition, ctx.out = x.seqs, 0, start, whole[:start+x.size]
				if !fn(&ctx) {
					b.Fatal("rejected")
				}
			}
		})
	}
	count := func(seqs []seqVals) block {
		x := block{seqs: seqs}
		for _, q := range seqs {
			x.size += q.ll + q.ml
			x.lits += q.ll
		}
		return x
	}
	for _, x := range []struct {
		name     string
		n        int
		separate bool
	}{{"source", 2000, false}, {"binary", 2000, false}, {"json", 2000, false}, {"xml", 2000, false},
		{"source", 2000, true}, {"binary", 2000, true}, {"json", 2000, true}, {"xml", 2000, true}, {"source", 8, false}, {"source", 64, false}} {
		rng := check.NewRand(1)
		blocks := make([]block, max(4, 8000/x.n))
		for i := range blocks {
			blocks[i] = count(typical(rng, x.name, x.n, reach))
		}
		label := fmt.Sprintf("%s_n=%d", x.name, x.n)
		if x.separate {
			label += "_history"
		}
		bench(label, x.separate, false, reach, 0, blocks)
	}
	seqs := fixture(b)
	bench("real_n=3478", true, false, 4<<20, 0, []block{count(seqs)})
	if hasPrefetch {
		// offsets far beyond the caches, as in long distance mode
		const far = 128 << 20
		rng := check.NewRand(1)
		blocks := make([]block, 8)
		for i := range blocks {
			seqs := typical(rng, "source", 2000, reach)
			for j := range seqs {
				if rng.IntN(3) == 0 {
					seqs[j].mo = far/2 + rng.IntN(far/2)
				}
			}
			blocks[i] = count(seqs)
		}
		bench("far_n=2000", false, true, far, 64<<20, blocks)
	}
}
