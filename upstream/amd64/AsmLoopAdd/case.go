package loop

import (
	"testing"
)

func Check(t *testing.T) {
	t.Helper()

	for _, n := range []int{-1, 0, 1, 33, 100} {
		for _, step := range []int{-3, 0, 7} {
			if got, want := AsmLoopAdd(n, 2, step), 2+max(n, 0)*step; got != want {
				t.Fatalf("n=%d step=%d got %d want %d", n, step, got, want)
			}
		}
	}

}

func Measure(b *testing.B) {
	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		AsmLoopAdd(64, i, 3)
	}
}
