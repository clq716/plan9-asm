package parquet

import "testing"
import "bytes"

// AVX-512 dispatch is disabled to test the portable assembly branch.
var hasAVX512MinMaxBE128 bool

func sample(n int) [][16]byte {
	a := make([][16]byte, n)
	for i := range a {
		for j := range a[i] {
			a[i][j] = byte(131*i + j*31)
		}
	}
	return a
}

func Check(t *testing.T) {

	for _, n := range []int{0, 1, 2, 4, 15, 16, 17, 64, 257} {
		a := sample(n)
		var want []byte
		for _, v := range a {
			if want == nil || bytes.Compare(v[:], want) < 0 {
				want = append([]byte{}, v[:]...)
			}
		}
		if got := minBE128(a); !bytes.Equal(got, want) || (got == nil) != (want == nil) {
			t.Fatalf("n=%d got=%x want=%x", n, got, want)
		}
	}
}
func Measure(b *testing.B) {
	a := sample(1024)
	b.SetBytes(int64(len(a) * 16))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		minBE128(a)
	}
}
