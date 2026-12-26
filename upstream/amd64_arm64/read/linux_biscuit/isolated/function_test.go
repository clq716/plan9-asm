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
	n, err := w.Write([]byte{7, 0, 255})
	closeErr := w.Close()
	if err != nil || n != 3 {
		t.Fatalf("pipe write returned %d, %v", n, err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	fd := int32(r.Fd())
	buf := [6]byte{10, 20, 30, 40, 50, 60}
	p := unsafe.Pointer(&buf[1])
	if n := read(fd, p, 0); n != 0 {
		t.Fatalf("zero length returned %d", n)
	}
	if n := read(fd, p, 4); n != 3 {
		t.Fatalf("short read returned %d, want 3", n)
	}
	if n := read(fd, p, 1); n != 0 {
		t.Fatalf("EOF returned %d, want 0", n)
	}
	if want := [6]byte{10, 7, 0, 255, 50, 60}; buf != want {
		t.Fatalf("output and guard bytes = %v, want %v", buf, want)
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
	for i := 0; i < b.N; i++ {
		if n := read(fd, p, 1); n != 1 {
			b.Fatalf("read returned %d", n)
		}
	}
}
