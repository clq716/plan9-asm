package atomic

import (
	"testing"
	"unsafe"
)

func Check(t *testing.T) {
	t.Helper()

	var target int32
	for _, want := range []unsafe.Pointer{nil, unsafe.Pointer(&target)} {
		p := want
		if got := LoadPointer(&p); got != want || p != want {
			t.Fatal("unexpected pointer")
		}
	}

}

func Measure(b *testing.B) {
	b.ReportAllocs()
	p := unsafe.Pointer(new(int32))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		LoadPointer(&p)
	}
}
