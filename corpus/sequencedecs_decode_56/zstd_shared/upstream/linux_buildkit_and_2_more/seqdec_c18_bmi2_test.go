//go:build amd64 && !noasm && gc

package zstd

import "testing"

func init() { c18DecBMI2 = sequenceDecs_decode_56_bmi2 }

// TestC18DecodeBMI2 exercises the BMI2 decode kernel directly and checks its
// return code, decoded sequences and prevOffset updates against refDecode.
func TestC18DecodeBMI2(t *testing.T) {
	if c18DecBMI2 == nil {
		t.Skip("no bmi2 assembly")
	}
	literals := make([]byte, 16)
	n := 5
	ctx, s, br, seqs := c18NewDecodeCtx(n, literals, 2, 2, 4)
	wantRet := refDecode(s, br, ctx)
	wantSeqs := append([]seqVals(nil), seqs...)
	wantPrev := s.prevOffset
	wantLit := ctx.litRemain
	wantIter := ctx.iteration
	if wantRet != 0 {
		t.Fatalf("reference decode failed: %d", wantRet)
	}
	if wantSeqs[0] != (seqVals{ll: 2, ml: 2, mo: 7}) {
		t.Fatalf("unexpected first reference sequence: %+v (all %v)", wantSeqs[0], wantSeqs)
	}

	ctx2, s2, br2, seqs2 := c18NewDecodeCtx(n, literals, 2, 2, 4)
	ret := c18DecBMI2(s2, br2, ctx2)
	if ret != 0 {
		t.Fatalf("bmi2 decode returned %d", ret)
	}
	for i := range seqs2 {
		if seqs2[i] != wantSeqs[i] {
			t.Errorf("seqs[%d] = %+v, want %+v", i, seqs2[i], wantSeqs[i])
		}
	}
	if s2.prevOffset != wantPrev {
		t.Errorf("prevOffset = %v, want %v", s2.prevOffset, wantPrev)
	}
	if ctx2.litRemain != wantLit {
		t.Errorf("litRemain = %d, want %d", ctx2.litRemain, wantLit)
	}
	if ctx2.iteration != wantIter {
		t.Errorf("iteration = %d, want %d", ctx2.iteration, wantIter)
	}
}

func BenchmarkC18DecodeBMI2(b *testing.B) {
	if c18DecBMI2 == nil {
		b.Skip("no bmi2 assembly")
	}
	literals := make([]byte, 16)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx, s, br, _ := c18NewDecodeCtx(5, literals, 2, 2, 4)
		_ = c18DecBMI2(s, br, ctx)
	}
}
