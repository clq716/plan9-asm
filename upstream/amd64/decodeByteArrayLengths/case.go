package delta

import "testing"
import "slices"

func sample(n int) ([]uint32, []int32) {
	offsets, lengths := make([]uint32, n+1), make([]int32, n)
	for i := range lengths {
		lengths[i] = int32(i % 53)
		offsets[i+1] = offsets[i] + uint32(lengths[i])
	}
	return offsets, lengths
}

func Check(t *testing.T) {

	for _, n := range []int{1, 2, 3, 4, 5, 8, 9, 35, 999} {
		want, lengths := sample(n)
		got := make([]uint32, n+1)
		last, bad, large := decodeByteArrayLengths(got, lengths)
		if last != want[n] || bad != 0 || large || !slices.Equal(got, want) {
			t.Fatalf("n=%d got=%v want=%v", n, got, want)
		}
		if n > 1 {
			lengths[0] = 1<<31 - 1
			lengths[1] = 1
			if _, _, large := decodeByteArrayLengths(got, lengths); !large {
				t.Fatalf("n=%d missing overflow flag", n)
			}
		}
	}
}
func Measure(b *testing.B) {
	offsets, lengths := sample(1024)
	b.SetBytes(int64(4096))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decodeByteArrayLengths(offsets, lengths)
	}
}
