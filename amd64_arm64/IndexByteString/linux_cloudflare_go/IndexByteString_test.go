package bytealg

import "testing"



func TestIndexByteString(t *testing.T) {
	for _, c := range []struct {
		h    string
		b    byte
		want int
	}{{"", 'a', -1}, {"hello", 'l', 2}, {"hello", 'x', -1}} {
		if got := IndexByteString(c.h, c.b); got != c.want {
			t.Fatalf("IndexByteString(%q,%q) = %d want %d", c.h, c.b, got, c.want)
		}
	}
}

func BenchmarkIndexByteString(b *testing.B) {
	h := "the quick brown fox jumps over the lazy dog"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		IndexByteString(h, byte(i))
	}
}




