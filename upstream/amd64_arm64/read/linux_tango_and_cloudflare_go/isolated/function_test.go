//go:build linux && (amd64 || arm64)

package runtime

import (
	"os"
	"testing"
	"unsafe"
)

func TestRead(t *testing.T) {

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if n, err := w.Write([]byte{42}); err != nil || n != 1 {
		t.Fatalf("write n=%d: %v", n, err)
	}
	var x byte
	if n := read(int32(r.Fd()), unsafe.Pointer(&x), 1); n != 1 || x != 42 {
		t.Fatalf("n=%d, byte=%d", n, x)
	}
}

func BenchmarkRead(b *testing.B) {
	r, err := os.Open("/dev/zero")
	if err != nil {
		b.Fatal(err)
	}
	defer r.Close()
	fd := int32(r.Fd())
	var x byte
	p := unsafe.Pointer(&x)
	b.SetBytes(1)
	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		if n := read(fd, p, 1); n != 1 {
			b.Fatalf("n=%d", n)
		}
	}
}
