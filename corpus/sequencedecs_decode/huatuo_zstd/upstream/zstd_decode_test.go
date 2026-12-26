//go:build amd64 && !appengine && !noasm && gc

package zstd

import (
	"testing"
)

func testZstdDecodeKernel(t *testing.T, tag string, fn func(*sequenceDecs, *bitReader, *decodeAsmContext) int, fixture string, wantLTE56 bool) {
	t.Helper()
	checkZstdLayout(t)
	fx := loadFixture(t, fixture)
	s0, br0, _ := initFixtureState(t, fx)
	if got := lte56(s0); got != wantLTE56 {
		t.Fatalf("%s: fixture %s lte56bits=%v, want %v (caller dispatch condition)", tag, fixture, got, wantLTE56)
	}
	literals := make([]byte, fx.Lits+syncExtraTail)
	fillPattern(literals, 37, 11)
	s := *s0
	s.literals = literals
	br := *br0
	seqs := make([]seqVals, fx.N)
	ctx := decodeAsmContext{
		llTable:   s.litLengths.fse.dt[:maxTablesize],
		mlTable:   s.matchLengths.fse.dt[:maxTablesize],
		ofTable:   s.offsets.fse.dt[:maxTablesize],
		llState:   uint64(s.litLengths.state.state),
		mlState:   uint64(s.matchLengths.state.state),
		ofState:   uint64(s.offsets.state.state),
		iteration: len(seqs) - 1,
		seqs:      seqs,
		litRemain: len(literals),
	}
	errCode := fn(&s, &br, &ctx)
	if errCode != 0 {
		t.Fatalf("%s/%s: errCode=%d, want 0", tag, fixture, errCode)
	}
	for i := range seqs {
		if seqs[i] != fx.Seq[i] {
			t.Fatalf("%s/%s: seq[%d]=%+v, want %+v", tag, fixture, i, seqs[i], fx.Seq[i])
		}
	}
	if s.prevOffset != fx.Prev {
		t.Fatalf("%s/%s: prevOffset=%v, want %v", tag, fixture, s.prevOffset, fx.Prev)
	}
	if ctx.litRemain != len(literals)-fx.SumLL {
		t.Fatalf("%s/%s: litRemain=%d, want %d", tag, fixture, ctx.litRemain, len(literals)-fx.SumLL)
	}
	if ctx.iteration != -1 {
		t.Fatalf("%s/%s: iteration=%d, want -1 (decrements past the last sequence)", tag, fixture, ctx.iteration)
	}
	if err := br.close(); err != nil {
		t.Fatalf("%s/%s: br.close: %v", tag, fixture, err)
	}
}

func benchZstdDecodeKernel(b *testing.B, fn func(*sequenceDecs, *bitReader, *decodeAsmContext) int, fixture string) {
	fx := loadFixture(b, fixture)
	s0, br0, _ := initFixtureState(b, fx)
	literals := make([]byte, fx.Lits+syncExtraTail)
	fillPattern(literals, 37, 11)
	tmplS := *s0
	tmplS.literals = literals
	tmplBR := *br0
	seqs := make([]seqVals, fx.N)
	tmplCtx := decodeAsmContext{
		llTable:   tmplS.litLengths.fse.dt[:maxTablesize],
		mlTable:   tmplS.matchLengths.fse.dt[:maxTablesize],
		ofTable:   tmplS.offsets.fse.dt[:maxTablesize],
		llState:   uint64(tmplS.litLengths.state.state),
		mlState:   uint64(tmplS.matchLengths.state.state),
		ofState:   uint64(tmplS.offsets.state.state),
		iteration: len(seqs) - 1,
		seqs:      seqs,
		litRemain: len(literals),
	}
	const batch = 2048
	type state struct {
		s   sequenceDecs
		br  bitReader
		ctx decodeAsmContext
	}
	pool := make([]state, batch)
	reset := func(n int) {
		for i := 0; i < n; i++ {
			pool[i].s = tmplS
			pool[i].br = tmplBR
			pool[i].ctx = tmplCtx
		}
	}
	reset(batch)
	b.SetBytes(int64(len(literals) + fx.SumML))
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
			fn(&pool[i].s, &pool[i].br, &pool[i].ctx)
		}
		done += n
	}
	b.StopTimer()
	wantRemain := len(literals) - fx.SumLL
	last := b.N
	if last > batch {
		last = batch
		if r := b.N % batch; r != 0 {
			last = r
		}
	}
	for i := 0; i < last; i++ {
		if pool[i].ctx.litRemain != wantRemain || pool[i].s.prevOffset != fx.Prev {
			b.Fatalf("litRemain=%d prevOffset=%v", pool[i].ctx.litRemain, pool[i].s.prevOffset)
		}
		for j := range fx.Seq {
			if pool[i].ctx.seqs[j] != fx.Seq[j] {
				b.Fatalf("decoded sequence %d differs", j)
			}
		}
	}
	sinkZstd = byte(len(seqs))
}
