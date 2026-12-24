//go:build amd64 && !appengine && !noasm && gc

package zstd

import (
	"bytes"
	"testing"
)

type execCase struct {
	history  []byte
	literals []byte
	prefix   []byte
	seqs     []seqVals
	seqSize  int
	window   int
}

func buildExecCase() *execCase {
	history := make([]byte, 64)
	fillPattern(history, 17, 3)
	literals := make([]byte, 24)
	fillPattern(literals, 23, 9)
	prefix := make([]byte, 8)
	fillPattern(prefix, 7, 1)
	seqs := []seqVals{
		{ll: 3, ml: 5, mo: 2},   // in-output overlapping copy
		{ll: 2, ml: 4, mo: 10},  // in-output copy
		{ll: 0, ml: 3, mo: 27},  // starts in history (t=22, hist tail 5)
		{ll: 2, ml: 7, mo: 1},   // long overlapping copy
		{ll: 1, ml: 5, mo: 96},  // entirely from history index 3
	}
	seqSize := 0
	for _, q := range seqs {
		seqSize += q.ll + q.ml
	}
	// final trailing literals are appended by the caller; seqSize covers them.
	seqSize += len(literals) - 8
	return &execCase{history: history, literals: literals, prefix: prefix, seqs: seqs, seqSize: seqSize, window: 1024}
}

func buildExecCtx(t testingTB, c *execCase, seqs []seqVals) (executeAsmContext, []byte, []byte) {
	t.Helper()
	const guard = 32
	outLen := len(c.prefix) + c.seqSize
	backing := make([]byte, guard+outLen+guard)
	for i := range backing {
		backing[i] = 0x5a
	}
	out := backing[guard : guard+outLen : guard+outLen]
	copy(out, c.prefix)
	ctx := executeAsmContext{
		seqs:        seqs,
		seqIndex:    0,
		out:         out,
		history:     c.history,
		literals:    c.literals,
		outPosition: len(c.prefix),
		litPosition: 0,
		windowSize:  c.window,
	}
	return ctx, out, backing
}

func testZstdExecKernel(t *testing.T, tag string, fn func(*executeAsmContext) bool) {
	t.Helper()
	checkZstdLayout(t)
	c := buildExecCase()
	expected, err := applySequences(c.prefix, c.literals, c.history, c.seqs, c.window)
	if err != nil {
		t.Fatalf("%s: independent reference failed: %v", tag, err)
	}
	ctx, out, backing := buildExecCtx(t, c, c.seqs)
	if !fn(&ctx) {
		t.Fatalf("%s: execute returned false on legal sequences", tag)
	}
	sumLL, sumML := 0, 0
	for _, q := range c.seqs {
		sumLL += q.ll
		sumML += q.ml
	}
	wantPos := len(c.prefix) + sumLL + sumML
	if ctx.outPosition != wantPos {
		t.Fatalf("%s: outPosition=%d, want %d", tag, ctx.outPosition, wantPos)
	}
	if ctx.litPosition != sumLL {
		t.Fatalf("%s: litPosition=%d, want %d", tag, ctx.litPosition, sumLL)
	}
	if !bytes.Equal(out[:ctx.outPosition], expected[:ctx.outPosition]) {
		for j := 0; j < ctx.outPosition; j++ {
			if out[j] != expected[j] {
				t.Fatalf("%s: out[%d]=%#x want %#x", tag, j, out[j], expected[j])
			}
		}
	}
	// Caller appends the remaining literals after the last sequence.
	copy(out[ctx.outPosition:], c.literals[ctx.litPosition:])
	if !bytes.Equal(out, expected) {
		t.Fatalf("%s: final output differs", tag)
	}
	const guard = 32
	for i := 0; i < guard; i++ {
		if backing[i] != 0x5a {
			t.Fatalf("%s: wrote before output slice at %d", tag, i)
		}
		if backing[guard+len(out)+i] != 0x5a {
			t.Fatalf("%s: wrote past output capacity at %d", tag, guard+len(out)+i)
		}
	}

	// Boundary: a match offset larger than the available history must return
	// false without panicking.
	bad := append([]seqVals(nil), c.seqs...)
	bad[len(bad)-1].mo = 5000
	ctxb, outb, backingb := buildExecCtx(t, c, bad)
	if fn(&ctxb) {
		t.Fatalf("%s: out-of-range match offset accepted", tag)
	}
	for i := 0; i < guard; i++ {
		if backingb[i] != 0x5a || backingb[guard+len(outb)+i] != 0x5a {
			t.Fatalf("%s: error path wrote outside output slice", tag)
		}
	}
}

func benchZstdExecKernel(b *testing.B, fn func(*executeAsmContext) bool) {
	c := buildExecCase()
	tmplCtx, out, _ := buildExecCtx(b, c, c.seqs)
	expected, err := applySequences(c.prefix, c.literals, c.history, c.seqs, c.window)
	if err != nil {
		b.Fatalf("reference: %v", err)
	}
	sumLL, sumML := 0, 0
	for _, q := range c.seqs {
		sumLL += q.ll
		sumML += q.ml
	}
	wantPos := len(c.prefix) + sumLL + sumML
	const batch = 8192
	pool := make([]executeAsmContext, batch)
	for i := range pool {
		pool[i] = tmplCtx
	}
	prefixLen := len(c.prefix)
	reset := func(n int) {
		for i := 0; i < n; i++ {
			pool[i].outPosition = prefixLen
			pool[i].litPosition = 0
			pool[i].seqIndex = 0
		}
	}
	reset(batch)
	b.SetBytes(int64(len(c.prefix) + c.seqSize))
	b.ReportAllocs()
	b.ResetTimer()
	done := 0
	for done < b.N {
		n := b.N - done
		if n > batch {
			n = batch
		}
		if done > 0 {
			b.StopTimer()
			reset(batch)
			b.StartTimer()
		}
		for i := 0; i < n; i++ {
			fn(&pool[i])
		}
		done += n
	}
	b.StopTimer()
	last := b.N
	if last > batch {
		last = batch
		if r := b.N % batch; r != 0 {
			last = r
		}
	}
	for i := 0; i < last; i++ {
		if pool[i].outPosition != wantPos || pool[i].litPosition != sumLL {
			b.Fatalf("state mismatch outPos=%d litPos=%d", pool[i].outPosition, pool[i].litPosition)
		}
	}
	if !bytes.Equal(out[:wantPos], expected[:wantPos]) {
		b.Fatalf("output differs from reference")
	}
	sinkZstd = out[0]
}
