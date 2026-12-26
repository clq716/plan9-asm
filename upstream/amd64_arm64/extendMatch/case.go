package snappy

import "testing"
import "bytes"

func Check(t *testing.T) {

	for _, n := range []int{2, 7, 8, 9, 16, 31, 32, 33, 40, 257} {
		a := bytes.Repeat([]byte{'x'}, n)
		for pos := n; pos > 0; pos-- {
			if pos < n {
				a[pos] = 'y'
			}
			for j := 1; j <= n; j++ {
				end := j
				for end < n && a[end-j] == a[end] {
					end++
				}
				if got := extendMatch(a, 0, j); got != end {
					t.Fatalf("n=%d pos=%d j=%d got=%d want=%d", n, pos, j, got, end)
				}
			}
			if pos < n {
				a[pos] = 'x'
			}
		}
	}

}
func Measure(b *testing.B) {
	a := bytes.Repeat([]byte{'a'}, 1024)
	j := 16
	b.SetBytes(int64(len(a) - j))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		extendMatch(a, 0, j)
	}
}
