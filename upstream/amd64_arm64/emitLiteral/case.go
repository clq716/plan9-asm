package s2

import "testing"
import "bytes"

func Check(t *testing.T) {

	dst := make([]byte, 70000)
	data := bytes.Repeat([]byte{0x99}, 65536)
	for _, tc := range []struct {
		n    int
		want string
	}{
		{1, "\x00"},
		{2, "\x04"},
		{59, "\xe8"},
		{60, "\xec"},
		{61, "\xf0\x3c"},
		{62, "\xf0\x3d"},
		{254, "\xf0\xfd"},
		{255, "\xf0\xfe"},
		{256, "\xf0\xff"},
		{257, "\xf4\x00\x01"},
		{65534, "\xf4\xfd\xff"},
		{65535, "\xf4\xfe\xff"},
		{65536, "\xf4\xff\xff"},
	} {
		n := emitLiteral(dst, data[:tc.n])
		if n != tc.n+len(tc.want) || string(dst[:len(tc.want)]) != tc.want || !bytes.Equal(dst[len(tc.want):n], data[:tc.n]) {
			t.Fatal(tc.n)
		}
	}

}
func Measure(b *testing.B) {
	dst := make([]byte, 2048)
	src := bytes.Repeat([]byte{123}, 1024)
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		emitLiteral(dst, src)
	}
}
