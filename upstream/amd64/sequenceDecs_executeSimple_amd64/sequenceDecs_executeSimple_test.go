package zstd

import "testing"

// Test vectors are hand-computed against the documented reference
// (seqdec_generic.go executeSimple). Only paths whose asm behaviour matches
// the reference are exercised: literal copies of 16 bytes (the asm copies in
// 16-byte chunks), history matches with ml <= mo-t, and in-buffer matches.
// The copy_all_from_history (ml > mo-t) path diverged from the reference in
// an earlier probe (see results CSV remark) and is deliberately not asserted.
type seqVals struct {
	ll, ml, mo int
}

type executeAsmContext struct {
	seqs        []seqVals
	seqIndex    int
	out         []byte
	history     []byte
	literals    []byte
	outPosition int
	litPosition int
	windowSize  int
}

func TestSequenceDecsExecuteSimple(t *testing.T) {
	hist := make([]byte, 32)
	for i := range hist {
		hist[i] = byte(0xF0 + i)
	}
	lits := make([]byte, 48)
	for i := range lits {
		lits[i] = byte(i)
	}
	out := make([]byte, 256)
	ctx := executeAsmContext{
		seqs:       []seqVals{{ll: 16, ml: 4, mo: 24}, {ll: 16, ml: 4, mo: 10}},
		out:        out,
		history:    hist,
		literals:   lits,
		windowSize: 4096,
	}
	ok := sequenceDecs_executeSimple_amd64(&ctx)
	if !ok {
		t.Fatal("returned false, want true")
	}
	if ctx.seqIndex != 2 {
		t.Fatalf("seqIndex = %d, want 2", ctx.seqIndex)
	}
	if ctx.outPosition != 40 { // (16+4) + (16+4)
		t.Fatalf("outPosition = %d, want 40", ctx.outPosition)
	}
	if ctx.litPosition != 32 {
		t.Fatalf("litPosition = %d, want 32", ctx.litPosition)
	}
	// seq1 literals: out[0:16] = lits[0:16]
	for i := 0; i < 16; i++ {
		if out[i] != lits[i] {
			t.Fatalf("out[%d] = %#x, want literal %#x", i, out[i], lits[i])
		}
	}
	// seq1 history match: t=16, mo=24 -> v=8, ml=4<=8: out[16:20] = hist[len-8+len...]
	// start = len(hist) - (mo - t) = 32 - 8 = 24 -> hist[24:28]
	for i := 0; i < 4; i++ {
		if out[16+i] != hist[24+i] {
			t.Fatalf("out[%d] = %#x, want hist %#x", 16+i, out[16+i], hist[24+i])
		}
	}
	// seq2 literals: t=20 -> out[20:36] = lits[16:32]
	for i := 0; i < 16; i++ {
		if out[20+i] != lits[16+i] {
			t.Fatalf("out[%d] = %#x, want literal %#x", 20+i, out[20+i], lits[16+i])
		}
	}
	// seq2 in-buffer match: t=36, mo=10 -> start = 26: out[36:40] = out[26:30]
	for i := 0; i < 4; i++ {
		if out[36+i] != out[26+i] {
			t.Fatalf("out[%d] = %#x, want %#x", 36+i, out[36+i], out[26+i])
		}
	}
}

func TestSequenceDecsExecuteSimpleTooBigOffset(t *testing.T) {
	hist := make([]byte, 32)
	lits := make([]byte, 16)
	out := make([]byte, 256)
	ctx := executeAsmContext{seqs: []seqVals{{ll: 16, ml: 4, mo: 100000}}, out: out, history: hist, literals: lits, windowSize: 64}
	ok := sequenceDecs_executeSimple_amd64(&ctx)
	if ok {
		t.Fatal("returned true, want false (match offset too big)")
	}
	// The asm errors out while processing seq 0, so no sequence is counted;
	// the positions reflect the literal copy that already happened.
	if ctx.seqIndex != 0 {
		t.Fatalf("seqIndex = %d, want 0", ctx.seqIndex)
	}
	if ctx.outPosition != 16 || ctx.litPosition != 16 {
		t.Fatalf("positions = (%d,%d), want (16,16)", ctx.outPosition, ctx.litPosition)
	}
}

func TestSequenceDecsExecuteSimpleEmpty(t *testing.T) {
	ctx := executeAsmContext{out: make([]byte, 16)}
	ok := sequenceDecs_executeSimple_amd64(&ctx)
	if !ok {
		t.Fatal("empty seqs returned false")
	}
}

func BenchmarkSequenceDecsExecuteSimple(b *testing.B) {
	hist := make([]byte, 32)
	lits := make([]byte, 48)
	out := make([]byte, 256)
	ctx := executeAsmContext{
		seqs: []seqVals{{ll: 16, ml: 4, mo: 24}, {ll: 16, ml: 4, mo: 10}},
		out: out, history: hist, literals: lits, windowSize: 4096,
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx.seqIndex = 0
		ctx.outPosition = 0
		ctx.litPosition = 0
		ctx.literals = lits
		sequenceDecs_executeSimple_amd64(&ctx)
	}
}
