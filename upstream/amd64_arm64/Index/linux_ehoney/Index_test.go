package bytealg

import "testing"





func TestIndex(t *testing.T) {
	for _, c := range []struct {
		h, n string
		want int
	}{{"", "x", -1}, {"abc", "b", 1}, {"abcabc", "cab", 2}, {"abc", "abcd", -1}, {"aaa", "aa", 0}} {
		if got := Index([]byte(c.h), []byte(c.n)); got != c.want {
			t.Fatalf("Index(%q,%q) = %d want %d", c.h, c.n, got, c.want)
		}
	}
	if got := Index([]byte("hello world"), []byte("world")); got != 6 {
		t.Fatalf("got %d want 6", got)
	}
}

func BenchmarkIndex(b *testing.B) {
	h := []byte("the quick brown fox jumps over the lazy dog")
	n := []byte("lazy")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Index(h, n)
	}
}


