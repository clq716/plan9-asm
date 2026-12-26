package simd

import "testing"

func sample() []uint64 {
	xs := make([]uint64, 512)
	for i := 0; i < len(xs); i += 2 {
		xs[i], xs[i+1] = uint64(i), 1
	}
	return xs
}
func Check(t *testing.T) {

	xs := sample()
	for i := 0; i < 512; i++ {
		if got := int(Search(xs, uint64(i))); got != (i+1)/2 {
			t.Fatalf("key=%d got=%d", i, got)
		}
	}
	if got := Search(xs, 1<<62); got != 256 {
		t.Fatal(got)
	}

}
func Measure(b *testing.B) {
	xs := sample()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Search(xs, uint64(i&511))
	}
}
