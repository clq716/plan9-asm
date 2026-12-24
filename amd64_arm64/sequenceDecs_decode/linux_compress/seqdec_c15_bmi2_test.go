//go:build amd64

package zstd

import "testing"

func TestC15DecodeBMI2(t *testing.T) {
	if c15DecBMI2 == nil {
		t.Skip("no bmi2 assembly")
	}
	literals := make([]byte, 16)
	n := 5
	ctx, s, br, seqs := c15NewDecodeCtx(n, literals, 2, 2, 4)
	wantRet := refDecode(s, br, ctx)
	wantSeqs := append([]seqVals(nil), seqs...)
	if wantRet != 0 {
		t.Fatalf("reference decode failed: %d", wantRet)
	}
	ctx2, s2, br2, seqs2 := c15NewDecodeCtx(n, literals, 2, 2, 4)
	ret := c15DecBMI2(s2, br2, ctx2)
	if ret != 0 {
		t.Fatalf("bmi2 decode returned %d", ret)
	}
	for i := range seqs2 {
		if seqs2[i] != wantSeqs[i] {
			t.Errorf("seqs[%d] mismatch at %d: got %+v want %+v", i, i, seqs2[i], wantSeqs[i])
		}
	}
	if s2.prevOffset != s.prevOffset {
		t.Errorf("prevOffset = %v, want %v", s2.prevOffset, s.prevOffset)
	}
}

func BenchmarkC15DecodeBMI2(b *testing.B) {
	if c15DecBMI2 == nil {
		b.Skip("no bmi2 assembly")
	}
	literals := make([]byte, 16)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx, s, br, _ := c15NewDecodeCtx(5, literals, 2, 2, 4)
		_ = c15DecBMI2(s, br, ctx)
	}
}
