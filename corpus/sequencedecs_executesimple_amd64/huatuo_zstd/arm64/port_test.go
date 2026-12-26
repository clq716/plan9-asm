//go:build arm64 || plan9_record

// Copyright 2019+ Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style license; see the LICENSE
// file of github.com/klauspost/compress.

package zstd

import (
	"compress/flate"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(ctx *executeAsmContext) bool

// portOther is the arm64 version of klauspost/compress, for the benchmark.
var portOther portFn

// portSlack is the room that the amd64 original needs after output and literals. It
// leaves garbage there, so only the bytes of the sequences are compared.
const portSlack = 16

// refExecute follows the format definition byte by byte.
func refExecute(ctx *executeAsmContext) bool {
	if len(ctx.seqs) == 0 {
		return true
	}
	out, t, lit := ctx.out, ctx.outPosition, 0
	ok := true
	for ctx.seqIndex < len(ctx.seqs) {
		q := ctx.seqs[ctx.seqIndex]
		for i := 0; i < q.ll; i++ {
			out[t] = ctx.literals[lit]
			t++
			lit++
		}
		if q.mo < 0 || q.mo > t+len(ctx.history) || q.mo > ctx.windowSize {
			ok = false
			break
		}
		for i := 0; i < q.ml; i++ {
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

// portLen returns a length that is often at the edge of one or two vectors.
func portLen(rng *rand.Rand, lo int) int {
	switch rng.IntN(8) {
	case 0:
		return max(lo, 14+rng.IntN(5))
	case 1:
		return max(lo, 30+rng.IntN(5))
	case 2:
		return max(lo, 62+rng.IntN(5))
	case 3:
		return lo + rng.IntN(200)
	case 4:
		return lo
	default:
		return lo + rng.IntN(33)
	}
}

// portExec is one call: all fields are inputs, room is the number of bytes of
// output that valid sequences need.
type portExec struct {
	ctx  executeAsmContext
	room int
}

// newPortExec returns n sequences. The last one has a bad offset if bad is not 0.
func newPortExec(rng *rand.Rand, k, n, minML, bad int) portExec {
	hist := [...]int{0, rng.IntN(40), 60 + rng.IntN(300)}[rng.IntN(3)]
	t := [...]int{0, rng.IntN(40), 40 + rng.IntN(100)}[rng.IntN(3)]
	window := 1 << 20
	if rng.IntN(3) == 0 {
		window = 1 + rng.IntN(80)
	}
	c := executeAsmContext{outPosition: t, windowSize: window, litPosition: 77}
	c.seqs = golden.Place[seqVals](k, n)
	c.seqIndex = rng.IntN(3) * rng.IntN(n) / 2
	for i := range c.seqs[:c.seqIndex] { // must be skipped
		c.seqs[i] = seqVals{1 << 40, 1 << 40, 1 << 40}
	}
	lits := 0
	for i := c.seqIndex; i < n; i++ {
		q := seqVals{ll: portLen(rng, 0), ml: portLen(rng, minML)}
		t += q.ll
		limit := min(t+hist, window)
		if limit == 0 {
			q.ll++
			t++
			limit = 1
		}
		switch rng.IntN(8) {
		case 0, 1, 2: // likely to overlap
			q.mo = 1 + rng.IntN(min(limit, 70))
		case 3: // near the largest one
			q.mo = limit - rng.IntN(min(limit, 40))
		case 4: // around the start of the output
			q.mo = min(limit, max(1, t-2+rng.IntN(40)))
		case 5: // no gap between source and destination
			q.mo = min(limit, max(1, q.ml-1+rng.IntN(3)))
		default:
			q.mo = 1 + rng.IntN(limit)
		}
		if i == n-1 && bad != 0 {
			q.mo = limit + bad
		}
		lits += q.ll
		t += q.ml
		c.seqs[i] = q
	}
	c.literals = golden.Place[byte](k/2, lits+portSlack)
	golden.Fill(rng, c.literals)
	c.history = golden.Place[byte](k, hist)
	golden.Fill(rng, c.history)
	c.out = golden.Place[byte](k/2, t+portSlack)
	golden.Fill(rng, c.out)
	return portExec{c, t}
}

// call runs fn and compares it with the reference; more bytes than room may only
// have changed if wild is set.
func (x portExec) call(t *testing.T, where string, fn portFn, rec *golden.Recorder, name, group string, wild bool) *executeAsmContext {
	t.Helper()
	ctx, want := new(executeAsmContext), x.ctx
	*ctx = x.ctx
	want.out = slices.Clone(x.ctx.out)
	wantOK := refExecute(&want)
	var c *golden.Case
	if rec != nil {
		c = rec.Case(name, group, ctx.seqs, ctx.seqIndex, ctx.out, ctx.history, ctx.literals, ctx.outPosition, ctx.windowSize)
	}
	ok := fn(ctx)
	if b := *(*byte)(unsafe.Pointer(&ok)); b > 1 {
		t.Fatalf("%s: result %d is not a bool", where, b)
	}
	seen := len(ctx.out)
	if wild {
		seen = want.outPosition
	}
	if d := golden.Diff(ctx.out[:seen], want.out[:seen]); d != "" {
		t.Fatalf("%s: %s\nposition %d seqs %v", where, d, x.ctx.outPosition, ctx.seqs[x.ctx.seqIndex:])
	}
	if ok != wantOK || ctx.seqIndex != want.seqIndex || ctx.outPosition != want.outPosition || ctx.litPosition != want.litPosition {
		t.Fatalf("%s: got %v %d %d %d, want %v %d %d %d", where, ok, ctx.seqIndex, ctx.outPosition, ctx.litPosition,
			wantOK, want.seqIndex, want.outPosition, want.litPosition)
	}
	if len(ctx.seqs) != len(x.ctx.seqs) || len(ctx.out) != len(x.ctx.out) || len(ctx.history) != len(x.ctx.history) ||
		len(ctx.literals) != len(x.ctx.literals) || ctx.windowSize != x.ctx.windowSize {
		t.Fatalf("%s: other fields of the context were changed", where)
	}
	if c != nil {
		c.Out(ok, ctx.out[:seen], ctx.seqIndex, ctx.outPosition, ctx.litPosition)
	}
	return ctx
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 1200; i++ {
			bad := 0
			if i%8 >= 6 {
				bad = 1 + rng.IntN(3)*rng.IntN(100)
			}
			x := newPortExec(rng, i, 1+rng.IntN(1+i%13), 3, bad)
			ctx := x.call(t, fmt.Sprintf("%s case %d", im.Name, i), im.Fn, rec, im.Name, fmt.Sprint("i", i/20), portSlack > 0)
			if done := ctx.seqIndex == len(ctx.seqs); done != (bad == 0) {
				t.Fatalf("%s case %d: stopped at %d of %d sequences", im.Name, i, ctx.seqIndex, len(ctx.seqs))
			}
		}
		// no sequences: nothing is written back
		ctx := golden.New[executeAsmContext](1)
		*ctx = executeAsmContext{seqIndex: 3, outPosition: 5, litPosition: 7}
		c := rec.Case(im.Name, "empty", ctx.seqIndex)
		if ok := im.Fn(ctx); *(*byte)(unsafe.Pointer(&ok)) != 1 || ctx.seqIndex != 3 || ctx.outPosition != 5 || ctx.litPosition != 7 {
			t.Fatalf("%s: no sequences: %v %+v", im.Name, ok, *ctx)
		}
		c.Out(ctx.seqIndex, ctx.outPosition, ctx.litPosition)
	})
}

// TestPortOverlap covers all pairs of offset and match length up to two vectors,
// with the match in the output, in the history and across the border.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		lits, seq := make([]byte, 1+portSlack), make([]seqVals, 1)
		golden.Fill(rng, lits)
		for mo := 1; mo <= 66; mo++ {
			hist, out := golden.Buf[byte](mo), golden.Buf[byte](mo+80+portSlack)
			golden.Fill(rng, hist)
			fresh := make([]byte, len(out))
			golden.Fill(rng, fresh)
			for ml := 3; ml <= 66; ml += 1 + (mo+ml)%5 {
				for _, start := range []int{mo - 1, (mo * 5 >> 3) - 1, 0} { // one literal follows
					if start < 0 {
						continue
					}
					seq[0] = seqVals{1, ml, mo}
					copy(out, fresh)
					o := out[len(out)-start-1-ml-portSlack:]
					x := portExec{executeAsmContext{seqs: seq, out: o, history: hist, literals: lits, outPosition: start, windowSize: mo}, len(o) - portSlack}
					x.call(t, fmt.Sprintf("%s mo=%d ml=%d start=%d", im.Name, mo, ml, start), im.Fn, rec, im.Name, fmt.Sprint("mo", mo), portSlack > 0)
				}
			}
		}
	})
}

// portFixture returns the sequences of a real block with 3478 sequences, taken from
// zstd/testdata/seqs-want.zip of klauspost/compress (BSD-3-Clause).
func portFixture() []seqVals {
	raw, err := io.ReadAll(flate.NewReader(base64.NewDecoder(base64.StdEncoding, strings.NewReader(portFixtureData))))
	if err != nil {
		panic(err)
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

func portBench(b *testing.B, label string, seqs []seqVals, hist int) {
	lits, size, longest := 0, 0, 0
	for _, q := range seqs {
		longest = max(longest, q.mo-size-q.ll)
		lits += q.ll
		size += q.ll + q.ml
	}
	if longest > hist {
		b.Fatal("needs history ", longest)
	}
	rng := golden.NewRand(1)
	ctx0 := executeAsmContext{seqs: seqs, out: make([]byte, size+64), history: make([]byte, hist), literals: make([]byte, lits+64), windowSize: 1 << 23}
	golden.Fill(rng, ctx0.history)
	golden.Fill(rng, ctx0.literals)
	run := func(fn portFn, N int) {
		ctx := ctx0
		for i := 0; i < N; i++ {
			ctx.seqIndex, ctx.outPosition = 0, 0
			if !fn(&ctx) {
				b.Fatal("rejected")
			}
		}
	}
	golden.Bench(b, impls, label, size, run)
	golden.Ref(b, "go", label, size, func(N int) { run(refExecuteFast, N) })
	if portOther != nil {
		golden.Ref(b, "asm:klauspost", label, size, func(N int) { run(portOther, N) })
	}
}

// refExecuteFast is executeSimple of zstd/seqdec_generic.go.
func refExecuteFast(ctx *executeAsmContext) bool {
	out, hist, t, literals := ctx.out, ctx.history, ctx.outPosition, ctx.literals
	for i, seq := range ctx.seqs[ctx.seqIndex:] {
		copy(out[t:], literals[:seq.ll])
		t += seq.ll
		literals = literals[seq.ll:]
		if seq.mo > t+len(hist) || seq.mo > ctx.windowSize {
			ctx.seqIndex += i
			return false
		}
		if v := seq.mo - t; v > 0 {
			start := len(hist) - v
			if seq.ml > v {
				copy(out[t:], hist[start:])
				t += v
				seq.ml -= v
			} else {
				copy(out[t:], hist[start:start+seq.ml])
				t += seq.ml
				continue
			}
		}
		if seq.ml > 0 {
			start := t - seq.mo
			if seq.ml <= t-start {
				copy(out[t:], out[start:start+seq.ml])
				t += seq.ml
			} else {
				src := out[start : start+seq.ml]
				dst := out[t:]
				dst = dst[:len(src)]
				t += len(src)
				for i := range src {
					dst[i] = src[i]
				}
			}
		}
	}
	ctx.seqIndex, ctx.outPosition, ctx.litPosition = len(ctx.seqs), t, len(ctx.literals)-len(literals)
	return true
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	short := make([]seqVals, 256) // two thirds without literals, 5% overlapping
	for i := range short {
		q := seqVals{ll: max(0, rng.IntN(30)-20), ml: 3 + min(rng.IntN(30), rng.IntN(30), rng.IntN(60)), mo: 40 + rng.IntN(4000)}
		if rng.IntN(20) == 0 {
			q.mo = 1 + rng.IntN(8)
			q.ml += 10
			q.ll++
		}
		short[i] = q
	}
	short[0].ll = 9
	for _, n := range []int{1, 8, 256} {
		portBench(b, fmt.Sprint("n=", n), short[:n], 8192)
	}
	portBench(b, "real_n=3478", portFixture(), 1<<22)
	portBench(b, "long_n=4", []seqVals{{1000, 3000, 5000}, {3000, 2000, 1}, {20, 4000, 40}, {500, 10000, 13000}}, 8192)
}

const portFixtureData = "" +
	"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" +
	"cHZFzjfmc9A78DlCVuump/MaNjaeQLf/Bw=="
