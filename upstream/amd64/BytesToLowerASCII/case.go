package casetransform

import "testing"
import "bytes"

func Check(t *testing.T) {

	for n := 0; n <= 300; n++ {
		src := make([]byte, n)
		dst := bytes.Repeat([]byte{0xff}, n+2)
		for i := range src {
			src[i] = byte(i)
		}
		BytesToLowerASCII(dst[1:n+1], src)
		for i, c := range src {
			if c >= 'A' && c <= 'Z' {
				c += 32
			}
			if dst[i+1] != c {
				t.Fatalf("n=%d i=%d got=%d want=%d", n, i, dst[i+1], c)
			}
		}
		if dst[0] != 0xff || dst[n+1] != 0xff {
			t.Fatal("changed adjacent bytes")
		}
	}

}
func Measure(b *testing.B) {
	a := bytes.Repeat([]byte("MiXeD:Case!"), 128)
	dst := make([]byte, len(a))
	b.SetBytes(int64(len(a)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		BytesToLowerASCII(dst, a)
	}
}
