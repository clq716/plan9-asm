//go:build (amd64 || arm64) && !appengine && !noasm && gc

package zstd

import (
	"bytes"
	"testing"
)

const (
	syncPrefixLen = 64
)

type syncState struct {
	s        sequenceDecs
	br       bitReader
	literals []byte
	history  []byte
	out      []byte
	ctx      decodeSyncAsmContext
	expected []byte
	prefix   []byte
	tail     int
	refErr   error
}

func newSyncState(t testingTB, fx *seqFixture, historyLen int) *syncState {
	t.Helper()
	s0, br0, _ := initFixtureState(t, fx)
	literals := make([]byte, fx.Lits+syncExtraTail)
	fillPattern(literals, 37, 11)
	if historyLen == 0 {
		historyLen = fx.Win
	}
	history := make([]byte, historyLen)
	fillPattern(history, 29, 5)
	prefix := make([]byte, syncPrefixLen)
	fillPattern(prefix, 13, 7)
	capLen := syncPrefixLen + fx.SumLL + fx.SumML + (len(literals) - fx.SumLL) + 64
	out := make([]byte, syncPrefixLen, capLen)
	copy(out, prefix)
	s0.literals = literals
	s0.out = out
	s0.seqSize = 0
	s0.windowSize = fx.Win
	st := &syncState{
		s: *s0, br: *br0,
		literals: literals, history: history, out: out, prefix: prefix,
		tail: len(literals) - fx.SumLL,
	}
	st.ctx = decodeSyncAsmContext{
		llTable:     s0.litLengths.fse.dt[:maxTablesize],
		mlTable:     s0.matchLengths.fse.dt[:maxTablesize],
		ofTable:     s0.offsets.fse.dt[:maxTablesize],
		llState:     uint64(s0.litLengths.state.state),
		mlState:     uint64(s0.matchLengths.state.state),
		ofState:     uint64(s0.offsets.state.state),
		iteration:   fx.N - 1,
		litRemain:   len(literals),
		out:         out,
		outPosition: syncPrefixLen,
		literals:    literals,
		history:     history,
		windowSize:  fx.Win,
	}
	exp, err := applySequences(prefix, literals, history, fx.Seq, fx.Win)
	if err != nil {
		st.refErr = err
	} else {
		st.expected = exp
	}
	return st
}

func testZstdSyncKernel(t *testing.T, tag string, fn func(*sequenceDecs, *bitReader, *decodeSyncAsmContext) int, fixtures []string, safe bool) {
	t.Helper()
	checkZstdLayout(t)
	for _, name := range fixtures {
		fx := loadFixture(t, name)
		st := newSyncState(t, fx, 0)
		if st.refErr != nil {
			t.Fatalf("%s/%s: independent reference failed: %v", tag, name, st.refErr)
		}
		s, br, ctx := st.s, st.br, st.ctx
		errCode := fn(&s, &br, &ctx)
		if errCode != 0 {
			t.Fatalf("%s/%s: errCode=%d, want 0", tag, name, errCode)
		}
		wantPos := syncPrefixLen + fx.SumLL + fx.SumML
		if ctx.outPosition != wantPos {
			t.Fatalf("%s/%s: outPosition=%d, want %d", tag, name, ctx.outPosition, wantPos)
		}
		if ctx.litPosition != fx.SumLL {
			t.Fatalf("%s/%s: litPosition=%d, want %d", tag, name, ctx.litPosition, fx.SumLL)
		}
		if ctx.litRemain != st.tail {
			t.Fatalf("%s/%s: litRemain=%d, want %d", tag, name, ctx.litRemain, st.tail)
		}
		if s.seqSize != fx.SumLL+fx.SumML {
			t.Fatalf("%s/%s: s.seqSize=%d, want %d", tag, name, s.seqSize, fx.SumLL+fx.SumML)
		}
		if s.prevOffset != fx.Prev {
			t.Fatalf("%s/%s: prevOffset=%v, want %v", tag, name, s.prevOffset, fx.Prev)
		}
		if !bytes.Equal(st.out[:ctx.outPosition], st.expected[:ctx.outPosition]) {
			for j := 0; j < ctx.outPosition; j++ {
				if st.out[j] != st.expected[j] {
					t.Fatalf("%s/%s: out[%d]=%#x want %#x", tag, name, j, st.out[j], st.expected[j])
				}
			}
		}
		final := append(st.out[:ctx.outPosition:ctx.outPosition], st.literals[ctx.litPosition:]...)
		if !bytes.Equal(final, st.expected) {
			t.Fatalf("%s/%s: final output differs (len=%d want %d)", tag, name, len(final), len(st.expected))
		}
		if err := br.close(); err != nil {
			t.Fatalf("%s/%s: br.close: %v", tag, name, err)
		}

		// Boundary: match offset bigger than available history -> error code 3.
		stb := newSyncState(t, fx, 16)
		sb, brb, ctxb := stb.s, stb.br, stb.ctx
		code := fn(&sb, &brb, &ctxb)
		if code != errorMatchOffTooBig {
			t.Fatalf("%s/%s short-history: errCode=%d, want errorMatchOffTooBig(%d)", tag, name, code, errorMatchOffTooBig)
		}
	}

	if safe {
		// Boundary: zero output room -> errorNotEnoughSpace and no write past
		// the output slice capacity (guarded backing array).
		fx := loadFixture(t, fixtures[0])
		s0, br0, _ := initFixtureState(t, fx)
		literals := make([]byte, fx.Lits+syncExtraTail)
		fillPattern(literals, 37, 11)
		history := make([]byte, fx.Win)
		fillPattern(history, 29, 5)
		prefix := make([]byte, syncPrefixLen)
		fillPattern(prefix, 13, 7)
		const guard = 32
		backing := make([]byte, guard+syncPrefixLen+guard)
		for i := range backing {
			backing[i] = 0x5a
		}
		out := backing[guard : guard+syncPrefixLen : guard+syncPrefixLen]
		copy(out, prefix)
		s := *s0
		s.literals = literals
		s.out = out
		s.seqSize = 0
		s.windowSize = fx.Win
		br := *br0
		ctx := decodeSyncAsmContext{
			llTable:     s0.litLengths.fse.dt[:maxTablesize],
			mlTable:     s0.matchLengths.fse.dt[:maxTablesize],
			ofTable:     s0.offsets.fse.dt[:maxTablesize],
			llState:     uint64(s0.litLengths.state.state),
			mlState:     uint64(s0.matchLengths.state.state),
			ofState:     uint64(s0.offsets.state.state),
			iteration:   fx.N - 1,
			litRemain:   len(literals),
			out:         out,
			outPosition: len(out),
			literals:    literals,
			history:     history,
			windowSize:  fx.Win,
		}
		code := fn(&s, &br, &ctx)
		if code != errorNotEnoughSpace {
			t.Fatalf("%s zero-room boundary: errCode=%d, want errorNotEnoughSpace(%d)", tag, code, errorNotEnoughSpace)
		}
		for i := 0; i < guard; i++ {
			if backing[i] != 0x5a {
				t.Fatalf("%s zero-room boundary: wrote before output slice at backing[%d]", tag, i)
			}
			if backing[guard+syncPrefixLen+i] != 0x5a {
				t.Fatalf("%s zero-room boundary: wrote past output capacity at backing[%d]", tag, guard+syncPrefixLen+i)
			}
		}
		if !bytes.Equal(out, prefix) {
			t.Fatalf("%s zero-room boundary: output modified", tag)
		}
	}
}

func benchZstdSyncKernel(b *testing.B, fn func(*sequenceDecs, *bitReader, *decodeSyncAsmContext) int, fixture string) {
	fx := loadFixture(b, fixture)
	tmpl := newSyncState(b, fx, 0)
	const batch = 2048
	type state struct {
		s   sequenceDecs
		br  bitReader
		ctx decodeSyncAsmContext
	}
	pool := make([]state, batch)
	reset := func(n int) {
		for i := 0; i < n; i++ {
			pool[i].s = tmpl.s
			pool[i].br = tmpl.br
			pool[i].ctx = tmpl.ctx
		}
	}
	reset(batch)
	wantPos := syncPrefixLen + fx.SumLL + fx.SumML
	blockBytes := int64(fx.SumLL + fx.SumML + tmpl.tail)
	b.SetBytes(blockBytes)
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
	last := b.N
	if last > batch {
		last = batch
		if r := b.N % batch; r != 0 {
			last = r
		}
	}
	for i := 0; i < last; i++ {
		if pool[i].ctx.outPosition != wantPos || pool[i].ctx.litPosition != fx.SumLL ||
			pool[i].ctx.litRemain != tmpl.tail || pool[i].s.seqSize != fx.SumLL+fx.SumML || pool[i].s.prevOffset != fx.Prev {
			b.Fatalf("state mismatch outPos=%d litPos=%d litRemain=%d seqSize=%d prev=%v",
				pool[i].ctx.outPosition, pool[i].ctx.litPosition, pool[i].ctx.litRemain, pool[i].s.seqSize, pool[i].s.prevOffset)
		}
	}
	if !bytes.Equal(tmpl.out[:wantPos], tmpl.expected[:wantPos]) {
		b.Fatalf("output differs from reference")
	}
	sinkZstd = tmpl.out[0]
}
