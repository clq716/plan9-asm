//go:build linux && (amd64 || arm64)

package runtime

import (
	"syscall"
	"testing"
)

func TestPipe2(t *testing.T) {

	r, w, e := pipe2(0)
	if e != 0 {
		t.Fatalf("pipe errno %d", e)
	}
	defer syscall.Close(int(r))
	defer syscall.Close(int(w))
	if r < 0 || w < 0 || r == w {
		t.Fatalf("invalid descriptors %d %d", r, w)
	}
	if n, err := syscall.Write(int(w), []byte{42}); n != 1 || err != nil {
		t.Fatalf("write n=%d: %v", n, err)
	}
	var p [1]byte
	if n, err := syscall.Read(int(r), p[:]); n != 1 || err != nil || p[0] != 42 {
		t.Fatalf("read n=%d data=%x: %v", n, p, err)
	}
}

func BenchmarkPipe2(b *testing.B) {

	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		r, w, e := pipe2(0)
		if e != 0 {
			b.Fatalf("pipe errno %d", e)
		}
		syscall.Close(int(w))
		syscall.Close(int(r))
	}
}
