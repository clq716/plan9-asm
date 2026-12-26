package simd

import "testing"

func refMatch(m *[16]int8, h int8) uint16 {
	var mask uint16
	for i := 0; i < 16; i++ {
		if m[i] == h {
			mask |= 1 << uint(i)
		}
	}
	return mask
}

func TestMatchMetadata(t *testing.T) {
	cases := []struct {
		m [16]int8
		h int8
	}{
		{[16]int8{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}, 3},
		{[16]int8{-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1}, -1},
		{[16]int8{0, 127, -128, 0, 127, -128, 0, 127, -128, 0, 127, -128, 0, 127, -128, 5}, 127},
		{[16]int8{9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9}, 9},
		{[16]int8{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}, 42}, // no match
	}
	for ci, c := range cases {
		got := MatchMetadata(&c.m, c.h)
		want := refMatch(&c.m, c.h)
		if got != want {
			t.Fatalf("case %d: got %#x, want %#x", ci, got, want)
		}
	}
}

func BenchmarkMatchMetadata(b *testing.B) {
	var m [16]int8
	for i := range m {
		m[i] = int8(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		MatchMetadata(&m, int8(i))
	}
}
