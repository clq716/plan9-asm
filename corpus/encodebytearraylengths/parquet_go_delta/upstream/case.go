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
		offsets, want := sample(n)
		got := make([]int32, n)
		encodeByteArrayLengths(got, offsets)
		if !slices.Equal(got, want) {
			t.Fatalf("n=%d got=%v want=%v", n, got, want)
		}
	}
}
func Measure(b *testing.B) {
	offsets, lengths := sample(1024)
	b.SetBytes(int64(4096))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		encodeByteArrayLengths(lengths, offsets)
	}
}
