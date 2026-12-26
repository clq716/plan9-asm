package decoder

import "testing"
import "bytes"
import "unsafe"

func Check(t *testing.T) {

	for n := 32; n < 201; n++ {
		a := bytes.Repeat([]byte{'a'}, n)
		for pos := -1; pos < n; pos++ {
			if pos >= 0 {
				a[pos] = 34
			}
			if pos > 1 {
				a[pos-1] = 0x80
			}
			want := pos
			if pos < 0 {
				want = n
			}
			got, high := indexStringSpecialAVX2(unsafe.Pointer(&a[0]), n)
			if got != want || (high != 0) != (pos > 1) {
				t.Fatalf("n=%d pos=%d got=%d high=%x", n, pos, got, high)
			}
			if pos >= 0 {
				a[pos] = 'a'
			}
			if pos > 1 {
				a[pos-1] = 'a'
			}
		}
	}

}
func Measure(b *testing.B) {
	a := bytes.Repeat([]byte{'x'}, 1024)
	b.SetBytes(int64(len(a)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		indexStringSpecialAVX2(unsafe.Pointer(&a[0]), len(a))
	}
}
