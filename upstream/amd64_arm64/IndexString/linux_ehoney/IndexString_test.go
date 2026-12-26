package bytealg

import "testing"







func TestIndexString(t *testing.T) {
	for _, c := range []struct {
		h, n string
		want int
	}{{"abc", "b", 1}, {"abcabc", "cab", 2}, {"abc", "zz", -1}, {"", "x", -1}} {
		if got := IndexString(c.h, c.n); got != c.want {
			t.Fatalf("IndexString(%q,%q) = %d want %d", c.h, c.n, got, c.want)
		}
	}
}

func BenchmarkIndexString(b *testing.B) {
	h := "the quick brown fox jumps over the lazy dog"
	n := "lazy"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		IndexString(h, n)
	}
}
