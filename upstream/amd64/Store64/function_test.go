package runtime

import (
	"testing"
)

type Value = uint64

func TestImplementation(t *testing.T) {
	t.Helper()

	for _, old := range []Value{0, 17, ^Value(0)} {
		for _, val := range []Value{0, 7, 23, ^Value(0)} {
			x := old
			want := val
			Store64(&x, val)
			if x != want {
				t.Fatalf("old=%v operand=%v stored=%v want=%v", old, val, x, want)
			}
		}
	}
}

func BenchmarkImplementation(b *testing.B) {
	b.ReportAllocs()
	var p Value = 71
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Store64(&p, Value(i))
	}
}
