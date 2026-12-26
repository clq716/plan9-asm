//go:build amd64 || arm64

// Test of write(fd, p, n): pipe round trip with byte-exact expectation.
package biwrite

import (
	"bytes"
	"os"
	"syscall"
	"testing"
	"unsafe"
)

func TestWrite(t *testing.T) {
	if hackmode != 0 {
		t.Fatalf("hackmode = %d, want 0 (real syscall path)", hackmode)
	}
	var fds [2]int
	if err := syscall.Pipe(fds[:]); err != nil {
		t.Skip("pipe unavailable:", err)
	}
	defer syscall.Close(fds[0])
	defer syscall.Close(fds[1])
	msg := []byte("d12 write kernel round trip")
	n := write(uintptr(fds[1]), unsafe.Pointer(&msg[0]), int32(len(msg)))
	if int(n) != len(msg) {
		t.Fatalf("write = %d, want %d", n, len(msg))
	}
	buf := make([]byte, len(msg))
	m, _ := syscall.Read(fds[0], buf)
	if !bytes.Equal(buf[:m], msg) {
		t.Fatalf("round trip mismatch")
	}
}

func BenchmarkWrite(b *testing.B) {
	f, err := os.OpenFile("/dev/null", os.O_WRONLY, 0)
	if err != nil {
		b.Skip(err)
	}
	defer f.Close()
	msg := make([]byte, 64)
	p := unsafe.Pointer(&msg[0])
	fd := f.Fd()
	b.SetBytes(64)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		write(fd, p, 64)
	}
}
