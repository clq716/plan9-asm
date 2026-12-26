package log

import "testing"

import "strings"

func Check(t *testing.T) {
	for i := 0; i < 256; i++ {
		c := byte(i)
		want := c < 32 || c == '"' || c == '\'' || c == '<' || c == '\\'
		for _, offset := range []int{0, 15, 16, 31, 63} {
			a := []byte(strings.Repeat("x", 64))
			a[offset] = c
			if got := needEscapeBlocks(string(a)); got != want {
				t.Fatalf("byte %x offset=%d got=%t want=%t", c, offset, got, want)
			}
		}
	}
}
func Measure(b *testing.B) {
	s := strings.Repeat("x", 4096)
	b.SetBytes(int64(len(s)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		needEscapeBlocks(s)
	}
}
