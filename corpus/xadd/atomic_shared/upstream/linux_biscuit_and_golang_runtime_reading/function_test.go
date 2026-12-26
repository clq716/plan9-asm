package atomic

import (
	"testing"
)

type Value = uint32
type Delta = int32

func TestImplementation(t *testing.T) {
	t.Helper()

	for _, old := range []Value{0, 17, ^Value(0)} {
		for _, delta := range []Delta{0, 1, 7, ^Delta(0)} {
			x := old
			want := old + Value(delta)
			if got := Xadd(&x, delta); got != want || x != want {
				t.Fatalf("old=%v delta=%v result=%v stored=%v want=%v", old, delta, got, x, want)
			}
		}
	}
}

func BenchmarkImplementation(b *testing.B) {
	b.ReportAllocs()
	var p Value = 71
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Xadd(&p, 1)
	}
}
