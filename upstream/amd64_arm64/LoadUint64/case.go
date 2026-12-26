package atomic

import (
	"testing"
)

type Value = uint64

func Check(t *testing.T) {
	t.Helper()

	for _, want := range []Value{0, 1, 17, ^Value(0)} {
		x := want
		if got := LoadUint64(&x); got != want || x != want {
			t.Fatalf("got %v, want %v", got, want)
		}
	}

}

func Measure(b *testing.B) {
	b.ReportAllocs()
	var p Value = 71
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		LoadUint64(&p)
	}
}
