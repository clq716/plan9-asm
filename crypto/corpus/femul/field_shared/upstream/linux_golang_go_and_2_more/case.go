package field

import "testing"

func fill(p any, seed int) { p.(*Element).l0 = uint64(seed) }

func Check(t *testing.T) {
	t.Helper()
	for trial := 0; trial < 5; trial++ {
		var x0 Element
		w0 := x0
		var x1 Element
		fill(&x1, trial+2)
		w1 := x1
		var x2 Element
		fill(&x2, trial+3)
		w2 := x2
		feMul(&x0, &x1, &x2)
		reference(&w0, &w1, &w2)
		if x0 != w0 || x1 != w1 || x2 != w2 {
			t.Fatalf("reference mismatch for input %d", trial)
		}
	}
}
func Measure(b *testing.B) {
	b.ReportAllocs()
	var x0 Element
	var x1 Element
	var x2 Element
	trial := 1
	fill(&x1, trial+2)
	fill(&x2, trial+3)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		feMul(&x0, &x1, &x2)
	}
}
