//go:build amd64 || arm64

// Test of write1(fd, p, n): writes to a pipe and reads back; the bytes must
// round-trip and the return value must equal n.
package syswr

import (
	"bytes"
	"os"
	"syscall"
	"testing"
	"unsafe"
)

func TestWrite1(t *testing.T) {
	var fds [2]int
	if err := syscall.Pipe(fds[:]); err != nil {
		t.Skip("pipe unavailable:", err)
	}
	defer syscall.Close(fds[0])
	defer syscall.Close(fds[1])
	msg := []byte("plan9-asm write1 round trip")
	n := write1(uintptr(fds[1]), unsafe.Pointer(&msg[0]), int32(len(msg)))
	if int(n) != len(msg) {
		t.Fatalf("write1 = %d, want %d", n, len(msg))
	}
	buf := make([]byte, len(msg))
	m, _ := syscall.Read(fds[0], buf)
	if !bytes.Equal(buf[:m], msg) {
		t.Fatalf("round trip mismatch: %q vs %q", buf[:m], msg)
	}
}

func BenchmarkWrite1(b *testing.B) {
	f, err := os.OpenFile("/dev/null", os.O_WRONLY, 0)
	if err != nil {
		b.Skip("/dev/null unavailable:", err)
	}
	defer f.Close()
	msg := make([]byte, 64)
	p := unsafe.Pointer(&msg[0])
	fd := f.Fd()
	b.SetBytes(64)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		write1(fd, p, 64)
	}
}
