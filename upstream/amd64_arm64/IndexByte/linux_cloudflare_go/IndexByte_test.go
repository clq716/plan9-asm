package bytealg

import "testing"

func TestIndexByte(t *testing.T) {
	for _, c := range []struct {
		h    string
		b    byte
		want int
	}{
		{"", 'a', -1}, {"abc", 'b', 1}, {"abc", 'z', -1}, {"aaa", 'a', 0}, {"aabbcc", 'c', 4},
	} {
		if got := IndexByte([]byte(c.h), c.b); got != c.want {
			t.Fatalf("IndexByte(%q,%q) = %d want %d", c.h, c.b, got, c.want)
		}
	}
	h := []byte("the quick brown fox jumps over the lazy dog")
	for i := 0; i < len(h); i++ {
		want := -1
		for j := 0; j < len(h); j++ {
			if h[j] == h[i] {
				want = j
				break
			}
		}
		if got := IndexByte(h, h[i]); got != want {
			t.Fatalf("pos %d: got %d want %d", i, got, want)
		}
	}
}

func BenchmarkIndexByte(b *testing.B) {
	h := make([]byte, 4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		IndexByte(h, byte(i))
	}
}






