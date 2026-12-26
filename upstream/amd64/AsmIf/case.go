package ifelse

import (
	"testing"
)

func Check(t *testing.T) {
	t.Helper()

	for _, yes := range []bool{false, true} {
		want := 12
		if yes {
			want = -7
		}
		if got := AsmIf(yes, -7, 12); got != want {
			t.Fatalf("ok=%v got %d want %d", yes, got, want)
		}
	}

}

func Measure(b *testing.B) {
	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		AsmIf(i&1 != 0, 1, -2)
	}
}
