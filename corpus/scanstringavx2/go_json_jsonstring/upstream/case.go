package jsonstring

import "testing"
import "bytes"
import "unsafe"

type nibbleTables struct{ Lo, Hi [16]byte }

func table() nibbleTables {
	var t nibbleTables
	for i := range t.Lo {
		t.Lo[i] = 1
	}
	t.Hi[0], t.Hi[1] = 1, 1
	t.Hi[2], t.Hi[5] = 2, 4
	t.Lo[2] |= 2
	t.Lo[12] |= 4
	return t
}
func Check(t *testing.T) {

	tab := table()
	for n := 32; n < 136; n++ {
		a := bytes.Repeat([]byte{'x'}, n)
		if scanStringAVX2(unsafe.Pointer(&a[0]), n, &tab) != 0 {
			t.Fatal(n)
		}
		for i := range a {
			for _, c := range []byte{0, 31, 32, 34, 63, 92, 127, 128, 255} {
				a[i] = c
				got := scanStringAVX2(unsafe.Pointer(&a[0]), n, &tab)
				if (got != 0) != (c < 32 || c == 34 || c == 92) {
					t.Fatalf("n=%d i=%d c=%d got=%d", n, i, c, got)
				}
			}
			a[i] = 'x'
		}
	}

}
func Measure(b *testing.B) {
	a := bytes.Repeat([]byte{'x'}, 1024)
	tab := table()
	b.SetBytes(int64(len(a)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		scanStringAVX2(unsafe.Pointer(&a[0]), len(a), &tab)
	}
}
