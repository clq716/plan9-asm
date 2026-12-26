package mem

import "testing"
import "bytes"

func Check(t *testing.T) {

	for _, n := range []int{0, 1, 2, 3, 15, 16, 17, 31, 32, 33, 64, 65, 257, 3000} {
		x := bytes.Repeat([]byte{'x'}, n)
		for pos := -1; pos < n; pos++ {
			if pos >= 0 {
				x[pos] = 'A'
				if pos > 0 {
					x[pos-1] = 'B'
				}
			}
			if got, want := ContainsByte(x, 'A'), bytes.IndexByte(x, 'A') >= 0; got != want {
				t.Fatalf("n=%d pos=%d got=%v want=%v", n, pos, got, want)
			}
			if pos >= 0 {
				x[pos] = 'x'
			}
		}
	}
}
func Measure(b *testing.B) {
	x := bytes.Repeat([]byte{'x'}, 1024)
	x[1023] = 'A'
	b.SetBytes(int64(len(x)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ContainsByte(x, 'A')
	}
}
