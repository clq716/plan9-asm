package rtwrite

import (
	"bytes"
	"os"
	"syscall"
	"testing"
	"unsafe"
)

func TestWrite(t *testing.T) {
	var fds [2]int
	if err := syscall.Pipe(fds[:]); err != nil {
		t.Fatalf("pipe: %v", err)
	}
	defer syscall.Close(fds[0])
	defer syscall.Close(fds[1])

	// 1) Assembly write into a pipe; read back with the stdlib.
	msg := []byte("plan9-asm A batch write round trip")
	n := write(uintptr(fds[1]), unsafe.Pointer(&msg[0]), int32(len(msg)))
	if int(n) != len(msg) {
		t.Fatalf("write = %d, want %d", n, len(msg))
	}
	got := make([]byte, len(msg)+8)
	m, err := syscall.Read(fds[0], got)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !bytes.Equal(got[:m], msg) {
		t.Fatalf("round trip got %q, want %q", got[:m], msg)
	}

	// 2) Independent oracle: stdlib syscall.Write into the same pipe.
	oracle := []byte("stdlib oracle bytes")
	if on, err := syscall.Write(fds[1], oracle); err != nil || on != len(oracle) {
		t.Fatalf("oracle write = (%d, %v), want (%d, nil)", on, err, len(oracle))
	}
	m, err = syscall.Read(fds[0], got[:len(oracle)])
	if err != nil {
		t.Fatalf("read oracle: %v", err)
	}
	if !bytes.Equal(got[:m], oracle) {
		t.Fatalf("oracle round trip got %q, want %q", got[:m], oracle)
	}

	// 3) Boundary: zero-length write returns 0.
	if n := write(uintptr(fds[1]), unsafe.Pointer(&msg[0]), 0); n != 0 {
		t.Fatalf("write(len=0) = %d, want 0", n)
	}

	// 4) Boundary: error paths return -1 (the entries map negative errors to -1).
	if n := write(uintptr(fds[0]), unsafe.Pointer(&msg[0]), int32(len(msg))); n != -1 {
		t.Fatalf("write to read end = %d, want -1", n)
	}
	if n := write(^uintptr(0), unsafe.Pointer(&msg[0]), 1); n != -1 {
		t.Fatalf("write to invalid fd = %d, want -1", n)
	}

	// 5) Full-buffer write to /dev/null matches the stdlib oracle.
	f, err := os.OpenFile("/dev/null", os.O_WRONLY, 0)
	if err != nil {
		t.Fatalf("open /dev/null: %v", err)
	}
	defer f.Close()
	big := make([]byte, 4096)
	for i := range big {
		big[i] = byte(i)
	}
	if n := write(f.Fd(), unsafe.Pointer(&big[0]), int32(len(big))); int(n) != len(big) {
		t.Fatalf("write /dev/null = %d, want %d", n, len(big))
	}
	if n, err := syscall.Write(int(f.Fd()), big); err != nil || n != len(big) {
		t.Fatalf("oracle write /dev/null = (%d, %v), want (%d, nil)", n, err, len(big))
	}
}

func BenchmarkWrite(b *testing.B) {
	f, err := os.OpenFile("/dev/null", os.O_WRONLY, 0)
	if err != nil {
		b.Fatalf("open /dev/null: %v", err)
	}
	defer f.Close()
	buf := make([]byte, 64)
	p := unsafe.Pointer(&buf[0])
	fd := f.Fd()
	b.SetBytes(int64(len(buf)))
	b.ReportAllocs()
	b.ResetTimer()
	var n int32
	for i := 0; i < b.N; i++ {
		n = write(fd, p, int32(len(buf)))
	}
	b.StopTimer()
	if int(n) != len(buf) {
		b.Fatalf("write = %d, want %d", n, len(buf))
	}
}
