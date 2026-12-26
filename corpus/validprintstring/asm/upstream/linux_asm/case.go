package ascii

import "testing"
import "bytes"

func Check(t *testing.T) {

	for _, n := range []int{0, 1, 2, 8, 15, 16, 17, 31, 32, 33, 64, 129, 258} {
		x := bytes.Repeat([]byte{'X'}, n)
		if !ValidPrintString(string(x)) {
			t.Fatalf("Rejected ASCII n=%d", n)
		}
		if n == 0 {
			continue
		}
		for i := 0; i < 256; i++ {
			c := byte(i)
			x[n-1] = c
			if got, want := ValidPrintString(string(x)), (c >= 32 && c <= 126); got != want {
				t.Fatalf("n=%d c=%d got=%t want=%t", n, c, got, want)
			}
		}
	}

}
func Measure(b *testing.B) {
	a := string(bytes.Repeat([]byte("aB!"), 400))
	b.SetBytes(int64(len(a)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ValidPrintString(a)
	}
}
