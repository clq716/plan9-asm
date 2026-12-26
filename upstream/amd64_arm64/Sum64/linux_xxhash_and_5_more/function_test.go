// Adapted from cespare/xxhash/src/xxhash_test.go for the isolated assembly entry.
package xxhash

import (
	"strconv"
	"testing"
)

func TestSum64(t *testing.T) {
	const s63 = "Call me Ishmael. Some years ago--never mind how long precisely-"
	for _, tt := range []struct {
		input string

		want uint64
	}{
		{"", 0xef46db3751d8e999},
		{"a", 0xd24ec4f1a98c6e5b},
		{"as", 0x1c330fb2d66be179},
		{"asd", 0x631c37ce72a97393},
		{"asdf", 0x415872f599cea71e},
		{s63, 0x02a2e85470d6fd96},
	} {
		if got := Sum64([]byte(tt.input)); got != tt.want {
			t.Errorf("Sum64(%q) = %#x, want %#x", tt.input, got, tt.want)
		}
	}
}

func BenchmarkSum64(b *testing.B) {
	for _, size := range []int{8, 64, 1024, 64 << 10} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			input := make([]byte, size)
			for j := range input {
				input[j] = byte(j)
			}
			b.SetBytes(int64(size))
			b.ReportAllocs()
			b.ResetTimer()
			for j := 0; j < b.N; j++ {
				Sum64(input)
			}
		})
	}
}
